package role

import (
	"context"
	"database/sql"
	"errors"

	"visitor-guard/internal/enums"
	audit "visitor-guard/internal/models/audit"
	model "visitor-guard/internal/models/role"
	auditrepo "visitor-guard/internal/repositories/audit"
	"visitor-guard/internal/utils/database"
)

var ErrNotFound = errors.New("role not found")

type Repository interface {
	FindAll(ctx context.Context) ([]model.Role, error)
	Permissions(ctx context.Context, roleID int64) ([]string, error)
	Create(ctx context.Context, role model.Role, entry audit.Entry) (int64, error)
	Update(ctx context.Context, role model.Role, entry audit.Entry) error
	Delete(ctx context.Context, id int64, entry audit.Entry) error
}

type repository struct {
	conn *sql.DB
}

func NewRepository(conn *sql.DB) Repository {
	return &repository{conn}
}

func (r *repository) FindAll(ctx context.Context) ([]model.Role, error) {
	rows, err := r.conn.QueryContext(ctx, `
		SELECT r.id, r.name, r.description, COUNT(u.id)
		FROM roles r LEFT JOIN users u ON u.role_id = r.id AND u.deleted_at IS NULL
		GROUP BY r.id ORDER BY r.id`)
	roles, err := database.Collect(rows, err, func(rows *sql.Rows) (m model.Role, err error) {
		err = rows.Scan(&m.ID, &m.Name, &m.Description, &m.UserCount)
		return m, err
	})
	if err != nil {
		return nil, err
	}
	for i := range roles {
		if roles[i].Permissions, err = r.Permissions(ctx, roles[i].ID); err != nil {
			return nil, err
		}
	}
	return roles, nil
}

func (r *repository) Permissions(ctx context.Context, roleID int64) ([]string, error) {
	if roleID == enums.SuperAdminRoleID {
		return enums.AllPermissions(), nil
	}
	rows, err := r.conn.QueryContext(ctx, "SELECT permission FROM role_permissions WHERE role_id = ? ORDER BY permission", roleID)
	return database.Collect(rows, err, func(rows *sql.Rows) (p string, err error) {
		err = rows.Scan(&p)
		return p, err
	})
}

func (r *repository) Create(ctx context.Context, role model.Role, entry audit.Entry) (id int64, err error) {
	err = database.InTx(ctx, r.conn, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "INSERT INTO roles (name, description) VALUES (?, ?)", role.Name, role.Description)
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		entry.EntityID = &id
		if err := replacePermissions(ctx, tx, id, role.Permissions); err != nil {
			return err
		}
		return auditrepo.Record(ctx, tx, entry)
	})
	return id, err
}

func (r *repository) Update(ctx context.Context, role model.Role, entry audit.Entry) error {
	return database.InTx(ctx, r.conn, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE roles SET name = ?, description = ? WHERE id = ?", role.Name, role.Description, role.ID)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return errors.Join(err, ErrNotFound)
		}
		if err := replacePermissions(ctx, tx, role.ID, role.Permissions); err != nil {
			return err
		}
		return auditrepo.Record(ctx, tx, entry)
	})
}

func (r *repository) Delete(ctx context.Context, id int64, entry audit.Entry) error {
	return database.InTx(ctx, r.conn, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "DELETE FROM roles WHERE id = ?", id)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return errors.Join(err, ErrNotFound)
		}
		return auditrepo.Record(ctx, tx, entry)
	})
}

func replacePermissions(ctx context.Context, tx *sql.Tx, roleID int64, permissions []string) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM role_permissions WHERE role_id = ?", roleID); err != nil {
		return err
	}
	for _, p := range permissions {
		if _, err := tx.ExecContext(ctx, "INSERT INTO role_permissions (role_id, permission) VALUES (?, ?)", roleID, p); err != nil {
			return err
		}
	}
	return nil
}

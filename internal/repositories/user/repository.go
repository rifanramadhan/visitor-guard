package user

import (
	"context"
	"database/sql"
	"errors"
	"time"

	dto "visitor-guard/internal/dto/user"
	"visitor-guard/internal/enums"
	audit "visitor-guard/internal/models/audit"
	model "visitor-guard/internal/models/user"
	auditrepo "visitor-guard/internal/repositories/audit"
	"visitor-guard/internal/utils/database"
)

var ErrLastAdmin = errors.New("last active super admin")

const selectUser = `SELECT u.id, u.username, u.email, u.name, u.role_id, r.name, u.active, u.created_at
	FROM users u JOIN roles r ON r.id = u.role_id WHERE u.deleted_at IS NULL`

type Repository interface {
	Count(ctx context.Context) (int, error)
	FindAll(ctx context.Context, req dto.FilterRequest) ([]model.User, int, error)
	FindByID(ctx context.Context, id int64) (model.User, error)
	Create(ctx context.Context, account model.Account, entry audit.Entry) (int64, error)
	Update(ctx context.Context, account model.Account, entry audit.Entry) error
	Delete(ctx context.Context, id int64, entry audit.Entry) error
}

type repository struct {
	conn *sql.DB
}

func NewRepository(conn *sql.DB) Repository {
	return &repository{conn}
}

func (r *repository) Count(ctx context.Context) (n int, err error) {
	err = r.conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&n)
	return n, err
}

func (r *repository) FindAll(ctx context.Context, req dto.FilterRequest) ([]model.User, int, error) {
	const match = ` AND (u.name LIKE ?1 ESCAPE '\' OR u.username LIKE ?1 ESCAPE '\' OR u.email LIKE ?1 ESCAPE '\')`
	term := database.Contains(req.Query)
	var total int
	err := r.conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM users u WHERE u.deleted_at IS NULL"+match, term).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	limit, offset := req.Bounds()
	rows, err := r.conn.QueryContext(ctx, selectUser+match+" ORDER BY u.name, u.id LIMIT ?2 OFFSET ?3", term, limit, offset)
	users, err := database.Collect(rows, err, func(rows *sql.Rows) (model.User, error) { return scan(rows) })
	return users, total, err
}

func (r *repository) FindByID(ctx context.Context, id int64) (model.User, error) {
	return scan(r.conn.QueryRowContext(ctx, selectUser+" AND u.id = ?", id))
}

func (r *repository) Create(ctx context.Context, a model.Account, entry audit.Entry) (id int64, err error) {
	err = database.InTx(ctx, r.conn, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			INSERT INTO users (username, email, name, password_hash, role_id, active, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			a.Username, a.Email, a.Name, a.PasswordHash, a.RoleID, a.Active, database.Timestamp(time.Now()))
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		entry.EntityID = &id
		return auditrepo.Record(ctx, tx, entry)
	})
	return id, err
}

func (r *repository) Update(ctx context.Context, a model.Account, entry audit.Entry) error {
	return database.InTx(ctx, r.conn, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `
			UPDATE users SET username = ?, email = ?, name = ?, role_id = ?, active = ?,
				password_hash = CASE WHEN ?6 = '' THEN password_hash ELSE ?6 END
			WHERE id = ?7 AND deleted_at IS NULL`,
			a.Username, a.Email, a.Name, a.RoleID, a.Active, a.PasswordHash, a.ID)
		if err != nil {
			return err
		}
		if !a.Active || a.PasswordHash != "" {
			if err := revokeSessions(ctx, tx, a.ID); err != nil {
				return err
			}
		}
		return finish(ctx, tx, entry)
	})
}

func (r *repository) Delete(ctx context.Context, id int64, entry audit.Entry) error {
	return database.InTx(ctx, r.conn, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "UPDATE users SET active = 0, deleted_at = ? WHERE id = ? AND deleted_at IS NULL",
			database.Timestamp(time.Now()), id)
		if err != nil {
			return err
		}
		if err := revokeSessions(ctx, tx, id); err != nil {
			return err
		}
		return finish(ctx, tx, entry)
	})
}

func revokeSessions(ctx context.Context, tx *sql.Tx, userID int64) error {
	_, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", userID)
	return err
}

func finish(ctx context.Context, tx *sql.Tx, entry audit.Entry) error {
	var admins int
	err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE role_id = ? AND active = 1", enums.SuperAdminRoleID).Scan(&admins)
	if err != nil {
		return err
	}
	if admins == 0 {
		return ErrLastAdmin
	}
	return auditrepo.Record(ctx, tx, entry)
}

func scan(row interface{ Scan(...any) error }) (u model.User, err error) {
	err = row.Scan(&u.ID, &u.Username, &u.Email, &u.Name, &u.RoleID, &u.Role, &u.Active, &u.CreatedAt)
	return u, err
}

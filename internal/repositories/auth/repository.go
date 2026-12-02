package auth

import (
	"context"
	"database/sql"
	"time"

	audit "visitor-guard/internal/models/audit"
	user "visitor-guard/internal/models/user"
	auditrepo "visitor-guard/internal/repositories/audit"
	"visitor-guard/internal/utils/database"
)

type Repository interface {
	FindAccount(ctx context.Context, identifier string) (user.Account, error)
	CountAttempt(ctx context.Context, key string, limit int, now, cutoff time.Time) (int, error)
	CreateSession(ctx context.Context, hash, attemptKey string, userID int64, expires time.Time, entry audit.Entry) error
	FindSessionUser(ctx context.Context, hash string, now time.Time) (user.User, error)
	DeleteSession(ctx context.Context, hash string, entry audit.Entry) error
}

type repository struct {
	conn *sql.DB
}

func NewRepository(conn *sql.DB) Repository {
	return &repository{conn}
}

func (r *repository) FindAccount(ctx context.Context, identifier string) (user.Account, error) {
	var a user.Account
	err := r.conn.QueryRowContext(ctx, `
		SELECT u.id, u.username, u.email, u.name, u.role_id, r.name, u.active, u.created_at, u.password_hash
		FROM users u JOIN roles r ON r.id = u.role_id
		WHERE (u.username = ?1 OR u.email = ?1) AND u.deleted_at IS NULL`, identifier).
		Scan(&a.ID, &a.Username, &a.Email, &a.Name, &a.RoleID, &a.Role, &a.Active, &a.CreatedAt, &a.PasswordHash)
	return a, err
}

func (r *repository) CountAttempt(ctx context.Context, key string, limit int, now, cutoff time.Time) (failed int, err error) {
	err = database.InTx(ctx, r.conn, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM login_attempts WHERE last_at <= ?", database.Timestamp(cutoff)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at <= ?", database.Timestamp(now)); err != nil {
			return err
		}
		return tx.QueryRowContext(ctx, `
			INSERT INTO login_attempts (account, failed, last_at) VALUES (?1, 1, ?2)
			ON CONFLICT (account) DO UPDATE SET
				failed = failed + 1,
				last_at = CASE WHEN failed >= ?3 THEN last_at ELSE excluded.last_at END
			RETURNING failed`, key, database.Timestamp(now), limit).Scan(&failed)
	})
	return failed, err
}

func (r *repository) CreateSession(ctx context.Context, hash, attemptKey string, userID int64, expires time.Time, entry audit.Entry) error {
	return database.InTx(ctx, r.conn, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM login_attempts WHERE account = ?", attemptKey); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?)",
			hash, userID, database.Timestamp(expires)); err != nil {
			return err
		}
		return auditrepo.Record(ctx, tx, entry)
	})
}

func (r *repository) FindSessionUser(ctx context.Context, hash string, now time.Time) (user.User, error) {
	var u user.User
	err := r.conn.QueryRowContext(ctx, `
		SELECT u.id, u.username, u.email, u.name, u.role_id, r.name, u.active, u.created_at
		FROM sessions s JOIN users u ON u.id = s.user_id JOIN roles r ON r.id = u.role_id
		WHERE s.token_hash = ? AND s.expires_at > ? AND u.active = 1 AND u.deleted_at IS NULL`,
		hash, database.Timestamp(now)).
		Scan(&u.ID, &u.Username, &u.Email, &u.Name, &u.RoleID, &u.Role, &u.Active, &u.CreatedAt)
	return u, err
}

func (r *repository) DeleteSession(ctx context.Context, hash string, entry audit.Entry) error {
	return database.InTx(ctx, r.conn, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash = ?", hash); err != nil {
			return err
		}
		return auditrepo.Record(ctx, tx, entry)
	})
}

package audit

import (
	"context"
	"database/sql"
	"time"

	dto "visitor-guard/internal/dto/audit"
	model "visitor-guard/internal/models/audit"
	"visitor-guard/internal/utils/database"
)

type Repository interface {
	Create(ctx context.Context, entry model.Entry) error
	FindAll(ctx context.Context, req dto.FilterRequest) ([]model.Log, int, error)
}

type repository struct {
	conn *sql.DB
}

func NewRepository(conn *sql.DB) Repository {
	return &repository{conn}
}

func Record(ctx context.Context, q database.Querier, e model.Entry) error {
	_, err := q.ExecContext(ctx,
		"INSERT INTO audit_logs (actor_id, action, entity, entity_id, ip, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		e.ActorID, e.Action, e.Entity, e.EntityID, e.IP, database.Timestamp(time.Now()))
	return err
}

func (r *repository) Create(ctx context.Context, entry model.Entry) error {
	return Record(ctx, r.conn, entry)
}

func (r *repository) FindAll(ctx context.Context, req dto.FilterRequest) ([]model.Log, int, error) {
	const where = " WHERE (?1 = '' OR a.action = ?1) AND (?2 = '' OR a.entity = ?2)"
	var total int
	err := r.conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM audit_logs a"+where, req.Action, req.Entity).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	limit, offset := req.Bounds()
	rows, err := r.conn.QueryContext(ctx, `
		SELECT a.id, COALESCE(u.name, ''), a.action, a.entity, a.entity_id, a.ip, a.created_at
		FROM audit_logs a LEFT JOIN users u ON u.id = a.actor_id`+where+`
		ORDER BY a.id DESC LIMIT ?3 OFFSET ?4`, req.Action, req.Entity, limit, offset)
	logs, err := database.Collect(rows, err, func(rows *sql.Rows) (l model.Log, err error) {
		err = rows.Scan(&l.ID, &l.Actor, &l.Action, &l.Entity, &l.EntityID, &l.IP, &l.CreatedAt)
		return l, err
	})
	return logs, total, err
}

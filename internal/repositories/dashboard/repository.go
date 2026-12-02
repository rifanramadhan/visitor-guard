package dashboard

import (
	"context"
	"database/sql"
	"time"

	model "visitor-guard/internal/models/dashboard"
	"visitor-guard/internal/utils/database"
)

const (
	ByHour = "%H"
	ByDay  = "%Y-%m-%d"
)

type Repository interface {
	Totals(ctx context.Context, from, to time.Time) (model.Totals, error)
	CheckIns(ctx context.Context, format string, from, to time.Time) (map[string]int, error)
	CheckOuts(ctx context.Context, format string, from, to time.Time) (map[string]int, error)
}

type repository struct {
	conn *sql.DB
}

func NewRepository(conn *sql.DB) Repository {
	return &repository{conn}
}

func (r *repository) Totals(ctx context.Context, from, to time.Time) (t model.Totals, err error) {
	err = r.conn.QueryRowContext(ctx, `
		SELECT COUNT(*),
			(SELECT COUNT(*) FROM visits WHERE status = 'checked_in'),
			(SELECT COUNT(*) FROM visits WHERE checked_out_at >= ?1 AND checked_out_at < ?2),
			COUNT(*) FILTER (WHERE category = 'regular'),
			COUNT(*) FILTER (WHERE category = 'vendor'),
			COUNT(*) FILTER (WHERE category = 'data_center')
		FROM visits WHERE checked_in_at >= ?1 AND checked_in_at < ?2`,
		database.Timestamp(from), database.Timestamp(to)).
		Scan(&t.Today, &t.Active, &t.CheckedOut, &t.Regular, &t.Vendor, &t.DataCenter)
	return t, err
}

func (r *repository) CheckIns(ctx context.Context, format string, from, to time.Time) (map[string]int, error) {
	return r.count(ctx, `SELECT strftime(?1, checked_in_at, '+7 hours') AS bucket, COUNT(*) FROM visits
		WHERE checked_in_at >= ?2 AND checked_in_at < ?3 GROUP BY bucket`, format, from, to)
}

func (r *repository) CheckOuts(ctx context.Context, format string, from, to time.Time) (map[string]int, error) {
	return r.count(ctx, `SELECT strftime(?1, checked_out_at, '+7 hours') AS bucket, COUNT(*) FROM visits
		WHERE checked_out_at >= ?2 AND checked_out_at < ?3 GROUP BY bucket`, format, from, to)
}

func (r *repository) count(ctx context.Context, query, format string, from, to time.Time) (map[string]int, error) {
	rows, err := r.conn.QueryContext(ctx, query, format, database.Timestamp(from), database.Timestamp(to))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var bucket string
		var n int
		if err := rows.Scan(&bucket, &n); err != nil {
			return nil, err
		}
		counts[bucket] = n
	}
	return counts, rows.Err()
}

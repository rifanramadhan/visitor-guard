package visit

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	dto "visitor-guard/internal/dto/visit"
	"visitor-guard/internal/enums"
	audit "visitor-guard/internal/models/audit"
	model "visitor-guard/internal/models/visit"
	auditrepo "visitor-guard/internal/repositories/audit"
	"visitor-guard/internal/utils/database"
)

var ErrNotActive = errors.New("visit is not checked in")

const (
	filter = ` WHERE (?1 = '' OR category = ?1) AND (?2 = '' OR status = ?2)
		AND (name LIKE ?3 ESCAPE '\' OR company LIKE ?3 ESCAPE '\' OR identity_number LIKE ?3 ESCAPE '\')`
	selectSummary = `SELECT id, document_type, identity_number, name, category, company, host, purpose,
		status, checked_in_at, checked_out_at FROM visits`
)

type Repository interface {
	FindAll(ctx context.Context, req dto.FilterRequest) ([]model.Summary, int, error)
	Export(ctx context.Context, req dto.FilterRequest, entry audit.Entry) ([]model.Summary, error)
	FindByID(ctx context.Context, id int64) (model.Visit, error)
	Create(ctx context.Context, visit model.Visit, entry audit.Entry) (model.Visit, error)
	CheckOut(ctx context.Context, id, userID int64, at time.Time, entry audit.Entry) error
}

type repository struct {
	conn *sql.DB
}

func NewRepository(conn *sql.DB) Repository {
	return &repository{conn}
}

func (r *repository) FindAll(ctx context.Context, req dto.FilterRequest) ([]model.Summary, int, error) {
	term := database.Contains(req.Query)
	var total int
	err := r.conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM visits"+filter, req.Category, req.Status, term).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	limit, offset := req.Bounds()
	rows, err := r.conn.QueryContext(ctx, selectSummary+filter+" ORDER BY checked_in_at DESC, id DESC LIMIT ?4 OFFSET ?5",
		req.Category, req.Status, term, limit, offset)
	visits, err := database.Collect(rows, err, scanSummary)
	return visits, total, err
}

func (r *repository) Export(ctx context.Context, req dto.FilterRequest, entry audit.Entry) ([]model.Summary, error) {
	if err := auditrepo.Record(ctx, r.conn, entry); err != nil {
		return nil, err
	}
	rows, err := r.conn.QueryContext(ctx, selectSummary+filter+" ORDER BY checked_in_at DESC, id DESC",
		req.Category, req.Status, database.Contains(req.Query))
	return database.Collect(rows, err, scanSummary)
}

func (r *repository) FindByID(ctx context.Context, id int64) (model.Visit, error) {
	var v model.Visit
	err := r.conn.QueryRowContext(ctx, `
		SELECT v.id, v.document_type, v.identity_number, v.name, v.birth_place, v.birth_date, v.gender, v.address,
			v.category, v.company, v.host, v.work_permit_number, v.purpose, v.photo, v.verifier_id, u.name,
			v.status, v.checked_in_at, v.checked_out_at
		FROM visits v JOIN users u ON u.id = v.verifier_id WHERE v.id = ?`, id).
		Scan(&v.ID, &v.DocumentType, &v.IdentityNumber, &v.Name, &v.BirthPlace, &v.BirthDate, &v.Gender, &v.Address,
			&v.Category, &v.Company, &v.Host, &v.WorkPermitNumber, &v.Purpose, &v.Photo, &v.VerifierID, &v.Verifier,
			&v.Status, &v.CheckedInAt, &v.CheckedOutAt)
	return v, err
}

func (r *repository) Create(ctx context.Context, v model.Visit, entry audit.Entry) (model.Visit, error) {
	err := database.InTx(ctx, r.conn, func(tx *sql.Tx) error {
		if err := issueWorkPermit(ctx, tx, &v); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `
			INSERT INTO visits (document_type, identity_number, name, birth_place, birth_date, gender, address,
				category, company, host, work_permit_number, purpose, photo, verifier_id, status, checked_in_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			v.DocumentType, v.IdentityNumber, v.Name, v.BirthPlace, v.BirthDate, v.Gender, v.Address,
			v.Category, v.Company, v.Host, v.WorkPermitNumber, v.Purpose, v.Photo, v.VerifierID,
			enums.StatusCheckedIn, v.CheckedInAt)
		if err != nil {
			return err
		}
		if v.ID, err = res.LastInsertId(); err != nil {
			return err
		}
		entry.EntityID = &v.ID
		return auditrepo.Record(ctx, tx, entry)
	})
	return v, err
}

func issueWorkPermit(ctx context.Context, tx *sql.Tx, v *model.Visit) error {
	if v.Category != enums.CategoryDataCenter {
		return nil
	}
	checkedIn, err := time.Parse(time.RFC3339, v.CheckedInAt)
	if err != nil {
		return err
	}
	year, sequence := checkedIn.In(database.WIB).Year(), 0
	err = tx.QueryRowContext(ctx, `
		INSERT INTO work_permit_counters (year, last) VALUES (?, 1)
		ON CONFLICT (year) DO UPDATE SET last = last + 1 RETURNING last`, year).Scan(&sequence)
	v.WorkPermitNumber = fmt.Sprintf("PTW-%d-%04d", year, sequence)
	return err
}

func (r *repository) CheckOut(ctx context.Context, id, userID int64, at time.Time, entry audit.Entry) error {
	return database.InTx(ctx, r.conn, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE visits SET status = 'checked_out', checked_out_at = ?, checked_out_by = ?
			WHERE id = ? AND status = 'checked_in'`, database.Timestamp(at), userID, id)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return errors.Join(err, ErrNotActive)
		}
		return auditrepo.Record(ctx, tx, entry)
	})
}

func scanSummary(rows *sql.Rows) (s model.Summary, err error) {
	err = rows.Scan(&s.ID, &s.DocumentType, &s.IdentityNumber, &s.Name, &s.Category, &s.Company, &s.Host, &s.Purpose,
		&s.Status, &s.CheckedInAt, &s.CheckedOutAt)
	return s, err
}

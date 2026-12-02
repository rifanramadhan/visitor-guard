package visit

import (
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	dto "visitor-guard/internal/dto/visit"
	"visitor-guard/internal/enums"
	user "visitor-guard/internal/models/user"
	model "visitor-guard/internal/models/visit"
	auditrepo "visitor-guard/internal/repositories/audit"
	repo "visitor-guard/internal/repositories/visit"
	"visitor-guard/internal/utils/database"
	"visitor-guard/internal/utils/photo"
	"visitor-guard/internal/utils/response"
)

var (
	nikPattern = regexp.MustCompile(`^\d{16}$`)
	simPattern = regexp.MustCompile(`^\d{12,16}$`)

	errNotFound = response.NotFound("Data kunjungan tidak ditemukan.")
)

type Service interface {
	FindAll(ctx context.Context, req dto.FilterRequest) (response.List[model.Summary], error)
	FindByID(ctx context.Context, actor user.Actor, id int64) (model.Visit, error)
	PhotoPath(ctx context.Context, actor user.Actor, id int64) (string, error)
	Export(ctx context.Context, actor user.Actor, req dto.FilterRequest, w io.Writer) error
	CheckIn(ctx context.Context, actor user.Actor, req dto.CheckInRequest) (model.Visit, error)
	CheckOut(ctx context.Context, actor user.Actor, id int64) error
}

type service struct {
	repo     repo.Repository
	audit    auditrepo.Repository
	photoDir string
}

func NewService(repo repo.Repository, audit auditrepo.Repository, photoDir string) Service {
	return &service{repo, audit, photoDir}
}

func (s *service) FindAll(ctx context.Context, req dto.FilterRequest) (response.List[model.Summary], error) {
	visits, total, err := s.repo.FindAll(ctx, normalize(req))
	for i := range visits {
		visits[i].IdentityNumber = mask(visits[i].IdentityNumber)
	}
	return response.List[model.Summary]{Items: visits, Total: total}, err
}

func (s *service) FindByID(ctx context.Context, actor user.Actor, id int64) (model.Visit, error) {
	return s.read(ctx, actor, id, "view")
}

func (s *service) PhotoPath(ctx context.Context, actor user.Actor, id int64) (string, error) {
	v, err := s.read(ctx, actor, id, "view_photo")
	return filepath.Join(s.photoDir, filepath.Base(v.Photo)), err
}

func (s *service) read(ctx context.Context, actor user.Actor, id int64, action string) (model.Visit, error) {
	v, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return v, errNotFound
	}
	if err != nil {
		return v, err
	}
	return v, s.audit.Create(ctx, actor.Entry(action, "visit", id))
}

func (s *service) Export(ctx context.Context, actor user.Actor, req dto.FilterRequest, w io.Writer) error {
	visits, err := s.repo.Export(ctx, normalize(req), actor.Entry("export", "visit", 0))
	if err != nil {
		return err
	}
	out := csv.NewWriter(w)
	out.Write([]string{"Nama", "Nomor Identitas", "Kategori", "Perusahaan", "PIC", "Keperluan", "Status", "Check-in (WIB)", "Check-out (WIB)"})
	for _, v := range visits {
		checkedOut := ""
		if v.CheckedOutAt != nil {
			checkedOut = local(*v.CheckedOutAt)
		}
		out.Write([]string{
			safeCell(v.Name), mask(v.IdentityNumber), v.Category, safeCell(v.Company), safeCell(v.Host),
			safeCell(v.Purpose), v.Status, local(v.CheckedInAt), checkedOut,
		})
	}
	out.Flush()
	return out.Error()
}

func (s *service) CheckIn(ctx context.Context, actor user.Actor, req dto.CheckInRequest) (model.Visit, error) {
	trim(&req)
	if err := validate(req); err != nil {
		return model.Visit{}, err
	}
	name, err := photo.Save(s.photoDir, req.Photo)
	if errors.Is(err, photo.ErrInvalid) {
		return model.Visit{}, response.Invalid(map[string]string{"photo": "Foto harus JPEG atau PNG, maksimum 5 MB."})
	}
	if err != nil {
		return model.Visit{}, err
	}
	created, err := s.repo.Create(ctx, toModel(req, name, actor.ID), actor.Entry("check_in", "visit", 0))
	if err != nil {
		if err := os.Remove(filepath.Join(s.photoDir, name)); err != nil {
			slog.Error("remove orphan photo", "error", err)
		}
	}
	if database.IsDuplicate(err) {
		return model.Visit{}, response.Conflict("Identitas ini masih berstatus check-in.")
	}
	return created, err
}

func (s *service) CheckOut(ctx context.Context, actor user.Actor, id int64) error {
	err := s.repo.CheckOut(ctx, id, actor.ID, time.Now(), actor.Entry("check_out", "visit", id))
	if !errors.Is(err, repo.ErrNotActive) {
		return err
	}
	if _, err := s.repo.FindByID(ctx, id); errors.Is(err, sql.ErrNoRows) {
		return errNotFound
	}
	return response.Conflict("Tamu ini sudah check-out.")
}

func normalize(req dto.FilterRequest) dto.FilterRequest {
	req.Query = strings.TrimSpace(req.Query)
	return req
}

func trim(req *dto.CheckInRequest) {
	for _, field := range []*string{
		&req.IdentityNumber, &req.Name, &req.BirthPlace, &req.BirthDate, &req.Address,
		&req.Company, &req.Host, &req.Purpose,
	} {
		*field = strings.TrimSpace(*field)
	}
}

func validate(req dto.CheckInRequest) error {
	fields := map[string]string{}
	require := func(ok bool, field, message string) {
		if !ok {
			fields[field] = message
		}
	}
	for field, value := range map[string]string{
		"birth_place": req.BirthPlace, "address": req.Address, "company": req.Company,
		"purpose": req.Purpose, "name": req.Name, "host": req.Host,
	} {
		require(utf8.RuneCountInString(value) <= 500, field, "Maksimum 500 karakter.")
	}
	switch req.DocumentType {
	case enums.DocumentKTP:
		require(nikPattern.MatchString(req.IdentityNumber), "identity_number", "NIK harus 16 digit.")
	case enums.DocumentSIM:
		require(simPattern.MatchString(req.IdentityNumber), "identity_number", "Nomor SIM harus 12-16 digit.")
	default:
		fields["document_type"] = "Pilih KTP atau SIM."
	}
	require(req.Name != "", "name", "Isi nama lengkap.")
	require(req.Host != "", "host", "Isi PIC yang dituju.")
	require(req.Purpose != "", "purpose", "Isi keperluan kunjungan.")
	require(slices.Contains([]string{"", "male", "female"}, req.Gender), "gender", "Jenis kelamin tidak valid.")
	if req.BirthDate != "" {
		born, err := time.Parse(time.DateOnly, req.BirthDate)
		require(err == nil && born.Before(time.Now()), "birth_date", "Tanggal lahir tidak valid.")
	}
	categories := []string{enums.CategoryRegular, enums.CategoryVendor, enums.CategoryDataCenter}
	require(slices.Contains(categories, req.Category), "category", "Pilih kategori tamu.")
	require(req.Verified, "verified", "Cocokkan data fisik sebelum check-in.")
	return response.Invalid(fields)
}

func toModel(req dto.CheckInRequest, photoName string, verifierID int64) model.Visit {
	return model.Visit{
		DocumentType: req.DocumentType, IdentityNumber: req.IdentityNumber, Name: req.Name,
		BirthPlace: req.BirthPlace, BirthDate: req.BirthDate, Gender: req.Gender, Address: req.Address,
		Category: req.Category, Company: req.Company, Host: req.Host,
		Purpose: req.Purpose, Photo: photoName, VerifierID: verifierID,
		CheckedInAt: database.Timestamp(time.Now()),
	}
}

func mask(number string) string {
	if len(number) < 12 {
		return "******"
	}
	return number[:6] + strings.Repeat("*", len(number)-10) + number[len(number)-4:]
}

func local(timestamp string) string {
	t, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		return timestamp
	}
	return t.In(database.WIB).Format(time.DateTime)
}

func safeCell(value string) string {
	if value != "" && strings.ContainsRune("=+-@\t\r", rune(value[0])) {
		return "'" + value
	}
	return value
}

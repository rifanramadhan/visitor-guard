package user

import (
	"context"
	"database/sql"
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	dto "visitor-guard/internal/dto/user"
	model "visitor-guard/internal/models/user"
	repo "visitor-guard/internal/repositories/user"
	rolesrv "visitor-guard/internal/services/role"
	"visitor-guard/internal/utils/database"
	"visitor-guard/internal/utils/response"
)

const (
	minPassword = 12
	maxPassword = 72
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9._-]{3,32}$`)

type Service interface {
	FindAll(ctx context.Context, req dto.FilterRequest) (response.List[model.User], error)
	EnsureAdmin(ctx context.Context, req dto.SaveRequest) error
	Create(ctx context.Context, actor model.Actor, req dto.SaveRequest) (int64, error)
	Update(ctx context.Context, actor model.Actor, id int64, req dto.SaveRequest) error
	Delete(ctx context.Context, actor model.Actor, id int64) error
}

type service struct {
	repo  repo.Repository
	roles rolesrv.Service
}

func NewService(repo repo.Repository, roles rolesrv.Service) Service {
	return &service{repo, roles}
}

func (s *service) FindAll(ctx context.Context, req dto.FilterRequest) (response.List[model.User], error) {
	users, total, err := s.repo.FindAll(ctx, req)
	return response.List[model.User]{Items: users, Total: total}, err
}

func (s *service) EnsureAdmin(ctx context.Context, req dto.SaveRequest) error {
	n, err := s.repo.Count(ctx)
	if err != nil || n > 0 {
		return err
	}
	_, err = s.Create(ctx, model.System(), req)
	return err
}

func (s *service) Create(ctx context.Context, actor model.Actor, req dto.SaveRequest) (int64, error) {
	account, err := s.build(ctx, actor, req, true)
	if err != nil {
		return 0, err
	}
	id, err := s.repo.Create(ctx, account, actor.Entry("create", "user", 0))
	return id, translate(err)
}

func (s *service) Update(ctx context.Context, actor model.Actor, id int64, req dto.SaveRequest) error {
	current, err := s.target(ctx, actor, id)
	if err != nil {
		return err
	}
	if id == actor.ID && (req.RoleID != current.RoleID || !req.Active) {
		return response.Forbidden("Anda tidak dapat mengubah role atau menonaktifkan akun sendiri.")
	}
	account, err := s.build(ctx, actor, req, false)
	if err != nil {
		return err
	}
	account.ID = id
	return translate(s.repo.Update(ctx, account, actor.Entry("update", "user", id)))
}

func (s *service) Delete(ctx context.Context, actor model.Actor, id int64) error {
	if id == actor.ID {
		return response.Forbidden("Anda tidak dapat menghapus akun sendiri.")
	}
	if _, err := s.target(ctx, actor, id); err != nil {
		return err
	}
	return translate(s.repo.Delete(ctx, id, actor.Entry("delete", "user", id)))
}

func (s *service) target(ctx context.Context, actor model.Actor, id int64) (model.User, error) {
	u, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return u, response.NotFound("Pengguna tidak ditemukan.")
	}
	if err != nil {
		return u, err
	}
	return u, s.requireManage(ctx, actor, u.RoleID)
}

func (s *service) requireManage(ctx context.Context, actor model.Actor, roleID int64) error {
	allowed, err := s.roles.CanManage(ctx, actor, roleID)
	if err == nil && !allowed {
		return response.Forbidden("Role pengguna ini di luar kewenangan Anda.")
	}
	return err
}

func (s *service) build(ctx context.Context, actor model.Actor, req dto.SaveRequest, passwordRequired bool) (model.Account, error) {
	req.Username = strings.ToLower(strings.TrimSpace(req.Username))
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Name = strings.TrimSpace(req.Name)
	if err := validate(req, passwordRequired); err != nil {
		return model.Account{}, err
	}
	if err := s.requireManage(ctx, actor, req.RoleID); err != nil {
		return model.Account{}, err
	}
	account := model.Account{User: model.User{
		Username: req.Username, Email: req.Email, Name: req.Name, RoleID: req.RoleID, Active: req.Active,
	}}
	if req.Password == "" {
		return account, nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	account.PasswordHash = string(hash)
	return account, err
}

func validate(req dto.SaveRequest, passwordRequired bool) error {
	fields := map[string]string{}
	if !usernamePattern.MatchString(req.Username) {
		fields["username"] = "3-32 karakter: huruf kecil, angka, titik, garis."
	}
	if address, err := mail.ParseAddress(req.Email); err != nil || address.Address != req.Email || len(req.Email) > 254 {
		fields["email"] = "Format email tidak valid."
	}
	if req.Name == "" || utf8.RuneCountInString(req.Name) > 100 {
		fields["name"] = "Isi nama, maksimum 100 karakter."
	}
	if req.RoleID < 1 {
		fields["role_id"] = "Pilih role."
	}
	if (passwordRequired || req.Password != "") && (len(req.Password) < minPassword || len(req.Password) > maxPassword) {
		fields["password"] = "Kata sandi harus 12-72 karakter."
	}
	return response.Invalid(fields)
}

func translate(err error) error {
	switch {
	case errors.Is(err, repo.ErrLastAdmin):
		return response.Conflict("Harus ada minimal satu Super Admin aktif.")
	case database.IsDuplicate(err):
		return response.Conflict("Username atau email sudah pernah dipakai.")
	case database.IsReferenced(err):
		return response.Invalid(map[string]string{"role_id": "Role tidak ditemukan."})
	}
	return err
}

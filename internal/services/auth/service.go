package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	dto "visitor-guard/internal/dto/auth"
	user "visitor-guard/internal/models/user"
	auditrepo "visitor-guard/internal/repositories/audit"
	repo "visitor-guard/internal/repositories/auth"
	rolerepo "visitor-guard/internal/repositories/role"
	"visitor-guard/internal/utils/response"
)

const (
	MaxAttempts   = 5
	LockDuration  = 15 * time.Minute
	SessionLength = 12 * time.Hour
	maxPassword   = 72
	maxIdentifier = 254
)

var (
	ErrBadLogin     = &response.Error{Status: http.StatusUnauthorized, Code: "bad_login", Message: "Username atau kata sandi tidak sesuai."}
	ErrLocked       = &response.Error{Status: http.StatusTooManyRequests, Code: "locked", Message: "Terlalu banyak percobaan gagal. Coba lagi dalam 15 menit."}
	ErrUnauthorized = &response.Error{Status: http.StatusUnauthorized, Code: "unauthorized", Message: "Sesi berakhir. Silakan masuk kembali."}
)

type Service interface {
	Login(ctx context.Context, req dto.LoginRequest, ip string) (user.User, string, error)
	Authenticate(ctx context.Context, token string) (user.User, error)
	Logout(ctx context.Context, actor user.Actor, token string) error
}

type service struct {
	repo      repo.Repository
	roles     rolerepo.Repository
	audit     auditrepo.Repository
	now       func() time.Time
	dummyHash []byte
}

func NewService(repo repo.Repository, roles rolerepo.Repository, audit auditrepo.Repository, now func() time.Time) (Service, error) {
	dummy, err := bcrypt.GenerateFromPassword([]byte("unused"), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &service{repo, roles, audit, now, dummy}, nil
}

func (s *service) Login(ctx context.Context, req dto.LoginRequest, ip string) (user.User, string, error) {
	req.Identifier = strings.ToLower(strings.TrimSpace(req.Identifier))
	if err := validate(req); err != nil {
		return user.User{}, "", err
	}
	account, err := s.repo.FindAccount(ctx, req.Identifier)
	found := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return user.User{}, "", err
	}
	key, hash := req.Identifier, s.dummyHash
	if found {
		key, hash = strings.ToLower(account.Username), []byte(account.PasswordHash)
	}
	now := s.now()
	failed, err := s.repo.CountAttempt(ctx, key, MaxAttempts, now, now.Add(-LockDuration))
	if err != nil {
		return user.User{}, "", err
	}
	if failed > MaxAttempts {
		return user.User{}, "", ErrLocked
	}
	matches := bcrypt.CompareHashAndPassword(hash, []byte(req.Password)) == nil
	if !found || !account.Active || !matches {
		return user.User{}, "", s.reject(ctx, account.ID, ip)
	}
	return s.start(ctx, user.Actor{User: account.User, IP: ip}, key)
}

func (s *service) Authenticate(ctx context.Context, token string) (user.User, error) {
	u, err := s.repo.FindSessionUser(ctx, hashToken(token), s.now())
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrUnauthorized
	}
	if err != nil {
		return u, err
	}
	u.Permissions, err = s.roles.Permissions(ctx, u.RoleID)
	return u, err
}

func (s *service) Logout(ctx context.Context, actor user.Actor, token string) error {
	return s.repo.DeleteSession(ctx, hashToken(token), actor.Entry("logout", "user", actor.ID))
}

func (s *service) reject(ctx context.Context, userID int64, ip string) error {
	if err := s.audit.Create(ctx, user.Actor{IP: ip}.Entry("login_failed", "user", userID)); err != nil {
		return err
	}
	return ErrBadLogin
}

func (s *service) start(ctx context.Context, actor user.Actor, key string) (user.User, string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return user.User{}, "", err
	}
	token := hex.EncodeToString(raw)
	expires := s.now().Add(SessionLength)
	err := s.repo.CreateSession(ctx, hashToken(token), key, actor.ID, expires, actor.Entry("login", "user", actor.ID))
	if err != nil {
		return user.User{}, "", err
	}
	u, err := s.Authenticate(ctx, token)
	return u, token, err
}

func validate(req dto.LoginRequest) error {
	fields := map[string]string{}
	if req.Identifier == "" || len(req.Identifier) > maxIdentifier {
		fields["identifier"] = "Isi username atau email."
	}
	if req.Password == "" {
		fields["password"] = "Isi kata sandi."
	}
	if len(req.Password) > maxPassword {
		fields["password"] = "Kata sandi terlalu panjang."
	}
	return response.Invalid(fields)
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

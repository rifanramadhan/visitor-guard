package role

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	dto "visitor-guard/internal/dto/role"
	"visitor-guard/internal/enums"
	model "visitor-guard/internal/models/role"
	user "visitor-guard/internal/models/user"
	repo "visitor-guard/internal/repositories/role"
	"visitor-guard/internal/utils/database"
	"visitor-guard/internal/utils/response"
)

type Service interface {
	FindAll(ctx context.Context) (response.List[model.Role], error)
	Options(ctx context.Context, actor user.Actor) ([]model.Option, error)
	CanManage(ctx context.Context, actor user.Actor, roleID int64) (bool, error)
	Create(ctx context.Context, actor user.Actor, req dto.SaveRequest) (int64, error)
	Update(ctx context.Context, actor user.Actor, id int64, req dto.SaveRequest) error
	Delete(ctx context.Context, actor user.Actor, id int64) error
}

type service struct {
	repo repo.Repository
}

func NewService(repo repo.Repository) Service {
	return &service{repo}
}

func (s *service) FindAll(ctx context.Context) (response.List[model.Role], error) {
	roles, err := s.repo.FindAll(ctx)
	return response.List[model.Role]{Items: roles, Total: len(roles)}, err
}

func (s *service) Options(ctx context.Context, actor user.Actor) ([]model.Option, error) {
	roles, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	options := []model.Option{}
	for _, r := range roles {
		if manageable(actor, r.ID, r.Permissions) {
			options = append(options, model.Option{ID: r.ID, Name: r.Name})
		}
	}
	return options, nil
}

func (s *service) CanManage(ctx context.Context, actor user.Actor, roleID int64) (bool, error) {
	permissions, err := s.repo.Permissions(ctx, roleID)
	return manageable(actor, roleID, permissions), err
}

func (s *service) Create(ctx context.Context, actor user.Actor, req dto.SaveRequest) (int64, error) {
	role, err := build(actor, req)
	if err != nil {
		return 0, err
	}
	id, err := s.repo.Create(ctx, role, actor.Entry("create", "role", 0))
	return id, translate(err)
}

func (s *service) Update(ctx context.Context, actor user.Actor, id int64, req dto.SaveRequest) error {
	if err := s.guard(ctx, actor, id); err != nil {
		return err
	}
	role, err := build(actor, req)
	if err != nil {
		return err
	}
	role.ID = id
	return translate(s.repo.Update(ctx, role, actor.Entry("update", "role", id)))
}

func (s *service) Delete(ctx context.Context, actor user.Actor, id int64) error {
	if err := s.guard(ctx, actor, id); err != nil {
		return err
	}
	return translate(s.repo.Delete(ctx, id, actor.Entry("delete", "role", id)))
}

func (s *service) guard(ctx context.Context, actor user.Actor, id int64) error {
	if id == enums.SuperAdminRoleID {
		return response.Forbidden("Role Super Admin tidak dapat diubah.")
	}
	if id == actor.RoleID {
		return response.Forbidden("Anda tidak dapat mengubah role sendiri.")
	}
	allowed, err := s.CanManage(ctx, actor, id)
	if err == nil && !allowed {
		return response.Forbidden("Role ini memiliki izin di luar kewenangan Anda.")
	}
	return err
}

func manageable(actor user.Actor, roleID int64, permissions []string) bool {
	if roleID == enums.SuperAdminRoleID {
		return actor.RoleID == enums.SuperAdminRoleID
	}
	return actor.CanGrant(permissions)
}

func build(actor user.Actor, req dto.SaveRequest) (model.Role, error) {
	name, description := strings.TrimSpace(req.Name), strings.TrimSpace(req.Description)
	fields := map[string]string{}
	if name == "" || utf8.RuneCountInString(name) > 60 {
		fields["name"] = "Isi nama role, maksimum 60 karakter."
	}
	if utf8.RuneCountInString(description) > 200 {
		fields["description"] = "Maksimum 200 karakter."
	}
	permissions := slices.Compact(slices.Sorted(slices.Values(req.Permissions)))
	for _, p := range permissions {
		if !slices.Contains(enums.AllPermissions(), p) {
			fields["permissions"] = "Izin tidak dikenal."
		}
	}
	if err := response.Invalid(fields); err != nil {
		return model.Role{}, err
	}
	if !actor.CanGrant(permissions) {
		return model.Role{}, response.Forbidden("Anda tidak dapat memberi izin yang tidak Anda miliki.")
	}
	return model.Role{Name: name, Description: description, Permissions: permissions}, nil
}

func translate(err error) error {
	switch {
	case errors.Is(err, repo.ErrNotFound):
		return response.NotFound("Role tidak ditemukan.")
	case database.IsDuplicate(err):
		return response.Invalid(map[string]string{"name": "Nama role sudah dipakai."})
	case database.IsReferenced(err):
		return response.Conflict("Role masih dipakai pengguna, termasuk pengguna yang sudah dihapus.")
	}
	return err
}

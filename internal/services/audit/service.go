package audit

import (
	"context"

	dto "visitor-guard/internal/dto/audit"
	model "visitor-guard/internal/models/audit"
	repo "visitor-guard/internal/repositories/audit"
	"visitor-guard/internal/utils/response"
)

type Service interface {
	FindAll(ctx context.Context, req dto.FilterRequest) (response.List[model.Log], error)
}

type service struct {
	repo repo.Repository
}

func NewService(repo repo.Repository) Service {
	return &service{repo}
}

func (s *service) FindAll(ctx context.Context, req dto.FilterRequest) (response.List[model.Log], error) {
	logs, total, err := s.repo.FindAll(ctx, req)
	return response.List[model.Log]{Items: logs, Total: total}, err
}

package dashboard

import (
	"context"
	"fmt"
	"time"

	model "visitor-guard/internal/models/dashboard"
	repo "visitor-guard/internal/repositories/dashboard"
	"visitor-guard/internal/utils/database"
)

type Service interface {
	Find(ctx context.Context, period string) (model.Dashboard, error)
}

type service struct {
	repo repo.Repository
}

func NewService(repo repo.Repository) Service {
	return &service{repo}
}

func (s *service) Find(ctx context.Context, period string) (model.Dashboard, error) {
	now := time.Now().In(database.WIB)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, database.WIB)
	tomorrow := today.AddDate(0, 0, 1)
	totals, err := s.repo.Totals(ctx, today, tomorrow)
	if err != nil {
		return model.Dashboard{}, err
	}
	from, format, labels := buckets(today, period)
	checkIns, err := s.repo.CheckIns(ctx, format, from, tomorrow)
	if err != nil {
		return model.Dashboard{}, err
	}
	checkOuts, err := s.repo.CheckOuts(ctx, format, from, tomorrow)
	if err != nil {
		return model.Dashboard{}, err
	}
	trend := make([]model.Point, len(labels))
	for i, label := range labels {
		trend[i] = model.Point{Label: label, CheckIn: checkIns[label], CheckOut: checkOuts[label]}
	}
	return model.Dashboard{Totals: totals, Trend: trend}, nil
}

func buckets(today time.Time, period string) (from time.Time, format string, labels []string) {
	days := map[string]int{"week": 7, "month": 30}[period]
	if days == 0 {
		for hour := range 24 {
			labels = append(labels, fmt.Sprintf("%02d", hour))
		}
		return today, repo.ByHour, labels
	}
	from = today.AddDate(0, 0, 1-days)
	for day := range days {
		labels = append(labels, from.AddDate(0, 0, day).Format(time.DateOnly))
	}
	return from, repo.ByDay, labels
}

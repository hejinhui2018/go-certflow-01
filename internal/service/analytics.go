package service

import (
	"context"

	"example.com/certflow/internal/query"
)

func (s *Service) Analytics(ctx context.Context) (query.Analytics, error) {
	_ = ctx
	stats := s.store.LedgerStats()
	summary := s.store.Summary(s.now())
	return query.BuildAnalytics(summary, s.Notifications(context.Background()), stats.EventCount, stats.KindCounts, s.now()), nil
}


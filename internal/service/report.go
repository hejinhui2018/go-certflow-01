package service

import (
	"context"

	"example.com/certflow/internal/domain"
)

func (s *Service) Report(ctx context.Context) (domain.Summary, error) {
	_ = ctx
	return s.store.Summary(s.now()), nil
}

func (s *Service) Notifications(ctx context.Context) []string {
	_ = ctx
	items := s.notifier.Snapshot()
	out := make([]string, 0, len(items))
	for _, note := range items {
		if note.Message != "" {
			out = append(out, note.Message)
		}
	}
	return out
}


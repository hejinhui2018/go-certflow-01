package service

import (
	"context"

	"example.com/certflow/internal/domain"
	"example.com/certflow/internal/query"
)

func (s *Service) Dashboard(ctx context.Context) (query.Dashboard, error) {
	_ = ctx
	summary := s.store.Summary(s.now())
	return query.BuildDashboard(summary, s.Notifications(context.Background()), s.policy, s.now()), nil
}

func (s *Service) Timeline(ctx context.Context, id string) ([]query.HistoryLine, error) {
	_ = ctx
	if _, ok := s.store.Get(id); !ok {
		return nil, domain.ErrNotFound
	}
	events := s.store.History(id)
	lines, err := query.BuildHistory(events)
	if err != nil {
		return nil, err
	}
	return lines, nil
}

func (s *Service) Export(ctx context.Context) (query.ExportDocument, error) {
	_ = ctx
	state := s.store.ExportState()
	warnings := s.Notifications(context.Background())
	histories := make(map[string][]query.HistoryLine, len(state.Certificates))
	for _, cert := range state.Certificates {
		lines, err := query.BuildHistory(s.store.History(cert.ID))
		if err != nil {
			return query.ExportDocument{}, err
		}
		histories[cert.ID] = lines
	}
	summary := s.store.Summary(s.now())
	return query.BuildExport(summary, state.Certificates, histories, warnings, s.now()), nil
}


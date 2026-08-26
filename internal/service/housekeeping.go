package service

import (
	"context"
	"time"

	"example.com/certflow/internal/query"
)

type HousekeepingReport struct {
	RanAt      time.Time        `json:"ran_at"`
	Recovered  bool             `json:"recovered"`
	Compacted  bool             `json:"compacted"`
	Revoked    int              `json:"revoked"`
	Dashboard  query.Dashboard  `json:"dashboard"`
	Analytics  query.Analytics  `json:"analytics"`
	Notes      []string         `json:"notes"`
}

func (s *Service) Housekeeping(ctx context.Context) (HousekeepingReport, error) {
	_ = ctx
	now := s.now()
	if err := s.Recover(context.Background()); err != nil {
		return HousekeepingReport{}, err
	}
	revoked, err := s.ReconcileExpired(context.Background())
	if err != nil {
		return HousekeepingReport{}, err
	}
	compacted := false
	stats := s.store.LedgerStats()
	if stats.EventCount > 12 {
		if err := s.Compact(context.Background()); err != nil {
			return HousekeepingReport{}, err
		}
		compacted = true
	}
	dashboard, err := s.Dashboard(context.Background())
	if err != nil {
		return HousekeepingReport{}, err
	}
	analytics, err := s.Analytics(context.Background())
	if err != nil {
		return HousekeepingReport{}, err
	}
	notes := append([]string{}, dashboard.Warnings...)
	if compacted {
		notes = append(notes, "journal compacted")
	}
	if len(revoked) > 0 {
		notes = append(notes, "expired certificates were revoked")
	}
	return HousekeepingReport{
		RanAt:     now,
		Recovered: true,
		Compacted: compacted,
		Revoked:   len(revoked),
		Dashboard: dashboard,
		Analytics: analytics,
		Notes:     notes,
	}, nil
}


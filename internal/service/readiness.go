package service

import (
	"context"
	"time"

	"example.com/certflow/internal/query"
)

type Readiness struct {
	CheckedAt time.Time     `json:"checked_at"`
	Ready     bool          `json:"ready"`
	Reason    string        `json:"reason"`
	Dashboard query.Dashboard `json:"dashboard"`
	Analytics query.Analytics `json:"analytics"`
}

func (s *Service) Readiness(ctx context.Context) (Readiness, error) {
	_ = ctx
	dashboard, err := s.Dashboard(context.Background())
	if err != nil {
		return Readiness{}, err
	}
	analytics, err := s.Analytics(context.Background())
	if err != nil {
		return Readiness{}, err
	}
	ready := dashboard.Status == "healthy" && analytics.Verdict != "action_required"
	reason := "service is ready"
	if !ready {
		reason = "service needs attention"
	}
	return Readiness{
		CheckedAt: s.now(),
		Ready:     ready,
		Reason:    reason,
		Dashboard: dashboard,
		Analytics: analytics,
	}, nil
}


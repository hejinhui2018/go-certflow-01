package service

import (
	"context"
	"fmt"

	"example.com/certflow/internal/domain"
	"example.com/certflow/internal/notify"
)

func (s *Service) Recover(ctx context.Context) error {
	_ = ctx
	if err := s.store.Recover(); err != nil {
		return err
	}
	s.metrics.incRecover()
	s.notifier.Publish(notify.Notification{
		Kind:    "recover",
		Message: fmt.Sprintf("store recovered with %d certificates", s.store.Count()),
		At:      s.now(),
	})
	return nil
}

func (s *Service) Compact(ctx context.Context) error {
	_ = ctx
	return s.store.Compact()
}

func (s *Service) ReconcileExpired(ctx context.Context) ([]domain.Certificate, error) {
	_ = ctx
	now := s.now()
	items, err := s.List(context.Background())
	if err != nil {
		return nil, err
	}
	var updated []domain.Certificate
	for _, cert := range items {
		if s.policy.Overdue(cert, now) && cert.State == domain.StateIssued {
			revoked, err := s.Revoke(context.Background(), domain.RevokeCommand{
				CertificateID: cert.ID,
				Actor:         "system",
				Reason:        "expired during recovery",
				RevokedAt:     now,
			})
			if err != nil {
				return nil, err
			}
			updated = append(updated, revoked)
		}
	}
	return updated, nil
}

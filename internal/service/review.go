package service

import (
	"context"
	"fmt"

	"example.com/certflow/internal/domain"
	"example.com/certflow/internal/notify"
)

func (s *Service) Review(ctx context.Context, cmd domain.ReviewCommand) (domain.Certificate, error) {
	_ = ctx
	if cmd.ReviewedAt.IsZero() {
		cmd.ReviewedAt = s.now()
	}
	if err := domain.ValidateReview(cmd); err != nil {
		return domain.Certificate{}, err
	}
	current, ok := s.store.Get(cmd.CertificateID)
	if !ok {
		return domain.Certificate{}, domain.ErrNotFound
	}
	if err := ensureReviewable(current); err != nil {
		return domain.Certificate{}, err
	}
	record, err := domain.NewEventRecord(0, domain.EventReview, cmd.CertificateID, cmd.Reviewer, cmd, cmd.ReviewedAt)
	if err != nil {
		return domain.Certificate{}, err
	}
	cert, err := s.store.Append(record)
	if err != nil {
		return domain.Certificate{}, err
	}
	s.metrics.incReview()
	status := "rejected"
	if cmd.Approved {
		status = "approved"
	}
	s.notifier.Publish(notify.Notification{
		Kind:          "review",
		CertificateID: cert.ID,
		Message:       fmt.Sprintf("certificate %s %s", cert.ID, status),
		At:            s.now(),
	})
	return cert, nil
}


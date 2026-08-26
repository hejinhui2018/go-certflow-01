package service

import (
	"context"
	"fmt"

	"example.com/certflow/internal/domain"
	"example.com/certflow/internal/id"
	"example.com/certflow/internal/notify"
)

func (s *Service) Intake(ctx context.Context, cmd domain.IntakeCommand) (domain.Certificate, error) {
	_ = ctx
	if cmd.CertificateID == "" {
		cmd.CertificateID = id.New("cert", s.now())
	}
	if cmd.ObservedAt.IsZero() {
		cmd.ObservedAt = s.now()
	}
	if err := domain.ValidateIntake(cmd); err != nil {
		return domain.Certificate{}, err
	}
	if current, ok := s.store.Get(cmd.CertificateID); ok {
		if err := ensureMutable(current); err != nil {
			return domain.Certificate{}, err
		}
	}
	record, err := domain.NewEventRecord(0, domain.EventIntake, cmd.CertificateID, cmd.Technician, cmd, cmd.ObservedAt)
	if err != nil {
		return domain.Certificate{}, err
	}
	cert, err := s.store.Append(record)
	if err != nil {
		return domain.Certificate{}, err
	}
	s.metrics.incIntake()
	s.notifier.Publish(notify.Notification{
		Kind:          "intake",
		CertificateID: cert.ID,
		Message:       fmt.Sprintf("certificate %s entered review", cert.ID),
		At:            s.now(),
	})
	return cert, nil
}


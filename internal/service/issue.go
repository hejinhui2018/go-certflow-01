package service

import (
	"context"
	"fmt"

	"example.com/certflow/internal/domain"
	"example.com/certflow/internal/notify"
)

func (s *Service) Issue(ctx context.Context, cmd domain.IssueCommand) (domain.Certificate, error) {
	_ = ctx
	cmd = normalizeIssueCommand(cmd, s.policy, s.now())
	if err := domain.ValidateIssue(cmd); err != nil {
		return domain.Certificate{}, err
	}
	current, ok := s.store.Get(cmd.CertificateID)
	if !ok {
		return domain.Certificate{}, domain.ErrNotFound
	}
	if err := ensureIssuable(current); err != nil {
		return domain.Certificate{}, err
	}
	record, err := domain.NewEventRecord(0, domain.EventIssue, cmd.CertificateID, cmd.Issuer, cmd, cmd.IssuedAt)
	if err != nil {
		return domain.Certificate{}, err
	}
	cert, err := s.store.Append(record)
	if err != nil {
		return domain.Certificate{}, err
	}
	s.metrics.incIssue()
	s.notifier.Publish(notify.Notification{
		Kind:          "issue",
		CertificateID: cert.ID,
		Message:       fmt.Sprintf("certificate %s issued as %s", cert.ID, cert.CertificateNumber),
		At:            s.now(),
	})
	return cert, nil
}

func (s *Service) Revoke(ctx context.Context, cmd domain.RevokeCommand) (domain.Certificate, error) {
	_ = ctx
	if cmd.RevokedAt.IsZero() {
		cmd.RevokedAt = s.now()
	}
	if err := domain.ValidateRevoke(cmd); err != nil {
		return domain.Certificate{}, err
	}
	current, ok := s.store.Get(cmd.CertificateID)
	if !ok {
		return domain.Certificate{}, domain.ErrNotFound
	}
	if err := ensureRevocable(current); err != nil {
		return domain.Certificate{}, err
	}
	record, err := domain.NewEventRecord(0, domain.EventRevoke, cmd.CertificateID, cmd.Actor, cmd, cmd.RevokedAt)
	if err != nil {
		return domain.Certificate{}, err
	}
	cert, err := s.store.Append(record)
	if err != nil {
		return domain.Certificate{}, err
	}
	s.metrics.incRevoke()
	s.notifier.Publish(notify.Notification{
		Kind:          "revoke",
		CertificateID: cert.ID,
		Message:       fmt.Sprintf("certificate %s revoked", cert.ID),
		At:            s.now(),
	})
	return cert, nil
}

func (s *Service) Archive(ctx context.Context, cmd domain.ArchiveCommand) (domain.Certificate, error) {
	_ = ctx
	if cmd.ArchivedAt.IsZero() {
		cmd.ArchivedAt = s.now()
	}
	if err := domain.ValidateArchive(cmd); err != nil {
		return domain.Certificate{}, err
	}
	current, ok := s.store.Get(cmd.CertificateID)
	if !ok {
		return domain.Certificate{}, domain.ErrNotFound
	}
	if err := ensureArchivable(current); err != nil {
		return domain.Certificate{}, err
	}
	record, err := domain.NewEventRecord(0, domain.EventArchive, cmd.CertificateID, cmd.Actor, cmd, cmd.ArchivedAt)
	if err != nil {
		return domain.Certificate{}, err
	}
	cert, err := s.store.Append(record)
	if err != nil {
		return domain.Certificate{}, err
	}
	s.metrics.incArchive()
	return cert, nil
}


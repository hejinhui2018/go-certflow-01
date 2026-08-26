package service

import (
	"fmt"
	"time"

	"example.com/certflow/internal/domain"
)

func ensureMutable(cert domain.Certificate) error {
	if cert.State == domain.StateIssued || cert.State == domain.StateRevoked || cert.State == domain.StateArchived {
		return fmt.Errorf("%w: %s is terminal", domain.ErrInvalidTransition, cert.State)
	}
	return nil
}

func ensureReviewable(cert domain.Certificate) error {
	if cert.State != domain.StateUnderReview && cert.State != domain.StateRejected {
		return fmt.Errorf("%w: %s is not reviewable", domain.ErrInvalidTransition, cert.State)
	}
	return nil
}

func ensureIssuable(cert domain.Certificate) error {
	if cert.State != domain.StateApproved {
		return fmt.Errorf("%w: %s is not approved", domain.ErrInvalidTransition, cert.State)
	}
	return nil
}

func ensureRevocable(cert domain.Certificate) error {
	if cert.State != domain.StateIssued {
		return fmt.Errorf("%w: %s is not issued", domain.ErrInvalidTransition, cert.State)
	}
	return nil
}

func ensureArchivable(cert domain.Certificate) error {
	switch cert.State {
	case domain.StateIssued, domain.StateRevoked, domain.StateRejected:
		return nil
	default:
		return fmt.Errorf("%w: %s is not archivable", domain.ErrInvalidTransition, cert.State)
	}
}

func normalizeIssueCommand(cmd domain.IssueCommand, policy domain.Policy, now time.Time) domain.IssueCommand {
	if cmd.IssuedAt.IsZero() {
		cmd.IssuedAt = now.UTC()
	}
	if cmd.ExpiresAt.IsZero() {
		cmd.ExpiresAt = policy.ExpiryFrom(cmd.IssuedAt)
	}
	return cmd
}


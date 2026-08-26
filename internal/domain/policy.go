package domain

import "time"

type Policy struct {
	IssueValidity  time.Duration
	ExpiryWarning  time.Duration
	ArchiveDelay   time.Duration
}

func DefaultPolicy() Policy {
	return Policy{
		IssueValidity:  30 * 24 * time.Hour,
		ExpiryWarning:  72 * time.Hour,
		ArchiveDelay:   14 * 24 * time.Hour,
	}
}

func (p Policy) Normalize() Policy {
	if p.IssueValidity <= 0 {
		p.IssueValidity = DefaultPolicy().IssueValidity
	}
	if p.ExpiryWarning <= 0 {
		p.ExpiryWarning = DefaultPolicy().ExpiryWarning
	}
	if p.ArchiveDelay <= 0 {
		p.ArchiveDelay = DefaultPolicy().ArchiveDelay
	}
	return p
}

func (p Policy) ExpiryFrom(at time.Time) time.Time {
	return at.UTC().Add(p.Normalize().IssueValidity)
}

func (p Policy) ExpiringSoon(cert Certificate, now time.Time) bool {
	if cert.State != StateIssued {
		return false
	}
	window := p.Normalize().ExpiryWarning
	return !cert.ExpiresAt.IsZero() && now.UTC().Add(window).After(cert.ExpiresAt)
}

func (p Policy) Overdue(cert Certificate, now time.Time) bool {
	return cert.State == StateIssued && !cert.ExpiresAt.IsZero() && now.UTC().After(cert.ExpiresAt)
}


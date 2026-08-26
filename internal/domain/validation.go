package domain

import (
	"fmt"
	"strings"
)

func ValidateIntake(cmd IntakeCommand) error {
	switch {
	case strings.TrimSpace(cmd.CertificateID) == "":
		return fmt.Errorf("%w: certificate id missing", ErrInvalidCommand)
	case strings.TrimSpace(cmd.AssetID) == "":
		return fmt.Errorf("%w: asset id missing", ErrInvalidCommand)
	case strings.TrimSpace(cmd.Technician) == "":
		return fmt.Errorf("%w: technician missing", ErrInvalidCommand)
	case strings.TrimSpace(cmd.Inspector) == "":
		return fmt.Errorf("%w: inspector missing", ErrInvalidCommand)
	case strings.TrimSpace(cmd.Method) == "":
		return fmt.Errorf("%w: method missing", ErrInvalidCommand)
	case cmd.Expected == 0:
		return fmt.Errorf("%w: expected value missing", ErrInvalidCommand)
	case cmd.Tolerance < 0:
		return fmt.Errorf("%w: tolerance cannot be negative", ErrInvalidCommand)
	}
	return nil
}

func ValidateReview(cmd ReviewCommand) error {
	switch {
	case strings.TrimSpace(cmd.CertificateID) == "":
		return fmt.Errorf("%w: certificate id missing", ErrInvalidCommand)
	case strings.TrimSpace(cmd.Reviewer) == "":
		return fmt.Errorf("%w: reviewer missing", ErrInvalidCommand)
	case !cmd.Approved && strings.TrimSpace(cmd.Reason) == "":
		return fmt.Errorf("%w: rejection reason missing", ErrInvalidCommand)
	}
	return nil
}

func ValidateIssue(cmd IssueCommand) error {
	switch {
	case strings.TrimSpace(cmd.CertificateID) == "":
		return fmt.Errorf("%w: certificate id missing", ErrInvalidCommand)
	case strings.TrimSpace(cmd.Issuer) == "":
		return fmt.Errorf("%w: issuer missing", ErrInvalidCommand)
	case strings.TrimSpace(cmd.CertificateNumber) == "":
		return fmt.Errorf("%w: certificate number missing", ErrInvalidCommand)
	case cmd.ExpiresAt.IsZero():
		return fmt.Errorf("%w: expires_at missing", ErrInvalidCommand)
	case !cmd.IssuedAt.IsZero() && !cmd.ExpiresAt.After(cmd.IssuedAt):
		return fmt.Errorf("%w: expiry must be after issue time", ErrInvalidCommand)
	}
	return nil
}

func ValidateRevoke(cmd RevokeCommand) error {
	switch {
	case strings.TrimSpace(cmd.CertificateID) == "":
		return fmt.Errorf("%w: certificate id missing", ErrInvalidCommand)
	case strings.TrimSpace(cmd.Actor) == "":
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	case strings.TrimSpace(cmd.Reason) == "":
		return fmt.Errorf("%w: revoke reason missing", ErrInvalidCommand)
	}
	return nil
}

func ValidateArchive(cmd ArchiveCommand) error {
	switch {
	case strings.TrimSpace(cmd.CertificateID) == "":
		return fmt.Errorf("%w: certificate id missing", ErrInvalidCommand)
	case strings.TrimSpace(cmd.Actor) == "":
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	case strings.TrimSpace(cmd.Reason) == "":
		return fmt.Errorf("%w: archive reason missing", ErrInvalidCommand)
	}
	return nil
}

func ValidateTransition(current State, next State) error {
	if current == next {
		return nil
	}
	if !current.CanTransitionTo(next) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, current, next)
	}
	return nil
}


package domain

import (
	"encoding/json"
	"fmt"
	"time"
)

type EventKind string

const (
	EventIntake  EventKind = "intake.recorded"
	EventReview  EventKind = "review.recorded"
	EventIssue   EventKind = "issue.recorded"
	EventRevoke  EventKind = "revoke.recorded"
	EventArchive EventKind = "archive.recorded"
)

type EventRecord struct {
	Sequence      int64           `json:"sequence"`
	Kind          EventKind       `json:"kind"`
	CertificateID string          `json:"certificate_id"`
	Actor         string          `json:"actor"`
	OccurredAt    time.Time       `json:"occurred_at"`
	Payload       json.RawMessage `json:"payload"`
}

func NewEventRecord(seq int64, kind EventKind, certificateID, actor string, payload any, at time.Time) (EventRecord, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return EventRecord{}, err
	}
	return EventRecord{
		Sequence:      seq,
		Kind:          kind,
		CertificateID: certificateID,
		Actor:         actor,
		OccurredAt:    at.UTC(),
		Payload:       body,
	}, nil
}

func (r EventRecord) DecodePayload(dst any) error {
	if len(r.Payload) == 0 {
		return nil
	}
	return json.Unmarshal(r.Payload, dst)
}

func ApplyEvent(cert *Certificate, record EventRecord) error {
	switch record.Kind {
	case EventIntake:
		var cmd IntakeCommand
		if err := record.DecodePayload(&cmd); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidPayload, err)
		}
		applyIntake(cert, cmd, record)
	case EventReview:
		var cmd ReviewCommand
		if err := record.DecodePayload(&cmd); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidPayload, err)
		}
		applyReview(cert, cmd, record)
	case EventIssue:
		var cmd IssueCommand
		if err := record.DecodePayload(&cmd); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidPayload, err)
		}
		applyIssue(cert, cmd, record)
	case EventRevoke:
		var cmd RevokeCommand
		if err := record.DecodePayload(&cmd); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidPayload, err)
		}
		applyRevoke(cert, cmd, record)
	case EventArchive:
		var cmd ArchiveCommand
		if err := record.DecodePayload(&cmd); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidPayload, err)
		}
		applyArchive(cert, cmd, record)
	default:
		return fmt.Errorf("%w: %s", ErrInvalidPayload, record.Kind)
	}
	cert.Touch(record.OccurredAt)
	return nil
}

func applyIntake(cert *Certificate, cmd IntakeCommand, record EventRecord) {
	if cert.ID == "" {
		cert.ID = cmd.CertificateID
	}
	cert.AssetID = cmd.AssetID
	cert.Technician = cmd.Technician
	cert.Inspector = cmd.Inspector
	cert.Measurement = Measurement{
		Observed:  cmd.Observed,
		Expected:  cmd.Expected,
		Tolerance: cmd.Tolerance,
		Unit:      cmd.Unit,
	}
	cert.Notes = append([]string{}, cmd.Notes...)
	cert.State = StateUnderReview
	cert.AddNote("intake recorded")
	if record.Actor != "" && cert.Technician == "" {
		cert.Technician = record.Actor
	}
}

func applyReview(cert *Certificate, cmd ReviewCommand, record EventRecord) {
	cert.Reviewer = cmd.Reviewer
	if cmd.Approved {
		cert.State = StateApproved
		cert.AddNote("review approved")
		return
	}
	cert.State = StateRejected
	cert.AddNote(cmd.Reason)
	if record.Actor != "" && cert.Reviewer == "" {
		cert.Reviewer = record.Actor
	}
}

func applyIssue(cert *Certificate, cmd IssueCommand, record EventRecord) {
	cert.State = StateIssued
	cert.CertificateNumber = cmd.CertificateNumber
	cert.IssuedAt = cmd.IssuedAt.UTC()
	cert.ExpiresAt = cmd.ExpiresAt.UTC()
	cert.AddNote("certificate issued")
	if record.Actor != "" && cert.Reviewer == "" {
		cert.Reviewer = record.Actor
	}
}

func applyRevoke(cert *Certificate, cmd RevokeCommand, record EventRecord) {
	cert.State = StateRevoked
	cert.RevokedAt = cmd.RevokedAt.UTC()
	cert.AddNote(cmd.Reason)
	if record.Actor != "" && cert.Reviewer == "" {
		cert.Reviewer = record.Actor
	}
}

func applyArchive(cert *Certificate, cmd ArchiveCommand, record EventRecord) {
	cert.State = StateArchived
	cert.ArchivedAt = cmd.ArchivedAt.UTC()
	cert.AddNote(cmd.Reason)
	if record.Actor != "" && cert.Reviewer == "" {
		cert.Reviewer = record.Actor
	}
}


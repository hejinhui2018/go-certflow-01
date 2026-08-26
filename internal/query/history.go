package query

import (
	"fmt"
	"time"

	"example.com/certflow/internal/domain"
)

type HistoryLine struct {
	Sequence      int64     `json:"sequence"`
	At            time.Time `json:"at"`
	CertificateID string    `json:"certificate_id"`
	Actor         string    `json:"actor"`
	Kind          string    `json:"kind"`
	State         string    `json:"state"`
	Note          string    `json:"note"`
}

func BuildHistory(cert domain.Certificate, records []domain.EventRecord) []HistoryLine {
	lines := make([]HistoryLine, 0, len(records))
	for _, record := range records {
		line := HistoryLine{
			Sequence:      record.Sequence,
			At:            record.OccurredAt,
			CertificateID: cert.ID,
			Actor:         record.Actor,
			Kind:          string(record.Kind),
			State:         cert.State.String(),
			Note:          historyNote(record, cert),
		}
		lines = append(lines, line)
	}
	return lines
}

func historyNote(record domain.EventRecord, cert domain.Certificate) string {
	switch record.Kind {
	case domain.EventIntake:
		return fmt.Sprintf("%s entered review for %s", cert.AssetID, cert.Technician)
	case domain.EventReview:
		if cert.State == domain.StateApproved {
			return "review approved"
		}
		return "review rejected"
	case domain.EventIssue:
		return fmt.Sprintf("issued as %s", cert.CertificateNumber)
	case domain.EventRevoke:
		return "revoked"
	case domain.EventArchive:
		return "archived"
	default:
		return "recorded"
	}
}


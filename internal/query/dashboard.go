package query

import (
	"time"

	"example.com/certflow/internal/domain"
)

type Dashboard struct {
	GeneratedAt   time.Time `json:"generated_at"`
	Status        string    `json:"status"`
	Warnings      []string  `json:"warnings"`
	OpenCount     int       `json:"open_count"`
	TerminalCount int       `json:"terminal_count"`
	Summary       domain.Summary `json:"summary"`
}

func BuildDashboard(summary domain.Summary, notes []string, policy domain.Policy, now time.Time) Dashboard {
	warnings := append([]string{}, notes...)
	if summary.Overdue > 0 {
		warnings = append(warnings, "some issued certificates are overdue")
	}
	if summary.ExpiringSoon > 0 {
		warnings = append(warnings, "some issued certificates are nearing expiry")
	}
	status := "healthy"
	if summary.Overdue > 0 {
		status = "attention_required"
	} else if summary.ExpiringSoon > 0 {
		status = "watch"
	}
	openCount := summary.Draft + summary.UnderReview + summary.Approved
	terminalCount := terminalCount(summary)
	if policy.ArchiveDelay > 0 && terminalCount > 0 {
		_ = policy.ArchiveDelay
	}
	return Dashboard{
		GeneratedAt:   now.UTC(),
		Status:        status,
		Warnings:      warnings,
		OpenCount:     openCount,
		TerminalCount: terminalCount,
		Summary:       summary,
	}
}

func terminalCount(summary domain.Summary) int {
	return summary.Issued + summary.Rejected + summary.Revoked + summary.Archived
}

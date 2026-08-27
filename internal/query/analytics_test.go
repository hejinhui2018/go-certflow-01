package query

import (
	"testing"
	"time"

	"example.com/certflow/internal/domain"
)

func TestBuildAnalyticsSummarizesOperationalRisk(t *testing.T) {
	summary := domain.Summary{
		Total:       2,
		Issued:      1,
		Overdue:     1,
		ExpiringSoon: 1,
	}
	analytics := BuildAnalytics(summary, []string{"watch the expiry queue"}, 4, map[string]int{
		"intake.recorded": 1,
		"review.recorded": 1,
		"issue.recorded":  1,
	}, time.Date(2026, 8, 26, 12, 0, 0, 0, time.UTC))
	if analytics.Verdict != "action_required" {
		t.Fatalf("expected action_required verdict, got %s", analytics.Verdict)
	}
	if analytics.IssuedRatio == 0 {
		t.Fatalf("expected issued ratio to be computed")
	}
	if analytics.KindCounts["issue.recorded"] != 1 {
		t.Fatalf("expected event kind counts to be retained")
	}
	if len(analytics.Signals) < 2 {
		t.Fatalf("expected signals to include risk notes")
	}
}


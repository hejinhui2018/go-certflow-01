package query

import (
	"fmt"
	"sort"
	"time"

	"example.com/certflow/internal/domain"
)

type Analytics struct {
	GeneratedAt time.Time         `json:"generated_at"`
	Verdict     string            `json:"verdict"`
	Signals     []string          `json:"signals"`
	EventCount  int               `json:"event_count"`
	IssuedRatio float64           `json:"issued_ratio"`
	OpenRatio   float64           `json:"open_ratio"`
	KindCounts  map[string]int    `json:"kind_counts"`
	Summary     domain.Summary    `json:"summary"`
}

func BuildAnalytics(summary domain.Summary, notes []string, eventCount int, kindCounts map[string]int, now time.Time) Analytics {
	signals := append([]string{}, notes...)
	openCount := summary.Draft + summary.UnderReview + summary.Approved
	total := summary.Total
	if total == 0 {
		total = 1
	}
	issuedRatio := float64(summary.Issued) / float64(total)
	openRatio := float64(openCount) / float64(total)
	verdict := "stable"
	if summary.Overdue > 0 {
		verdict = "action_required"
	} else if openCount > 0 && summary.Issued == 0 {
		verdict = "building"
	}
	if summary.ExpiringSoon > 0 {
		signals = append(signals, "expiry window approaching")
	}
	if summary.Overdue > 0 {
		signals = append(signals, "overdue certificates need review")
	}
	if eventCount == 0 {
		signals = append(signals, "no events have been recorded yet")
	}
	keys := make([]string, 0, len(kindCounts))
	for key := range kindCounts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	normalized := make(map[string]int, len(kindCounts))
	for _, key := range keys {
		normalized[key] = kindCounts[key]
	}
	if len(signals) == 0 {
		signals = []string{"normal operating range"}
	}
	signals = append(signals, fmt.Sprintf("%d event records", eventCount))
	return Analytics{
		GeneratedAt: now.UTC(),
		Verdict:     verdict,
		Signals:     signals,
		EventCount:  eventCount,
		IssuedRatio: issuedRatio,
		OpenRatio:   openRatio,
		KindCounts:  normalized,
		Summary:     summary,
	}
}


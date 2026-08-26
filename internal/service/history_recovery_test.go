package service

import (
	"context"
	"testing"
	"time"

	"example.com/certflow/internal/domain"
	"example.com/certflow/internal/notify"
	"example.com/certflow/internal/storage"
)

type historyClock struct{ now time.Time }

func (c historyClock) Now() time.Time { return c.now }

func TestHistorySurvivesCleanupAndRestart(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewStore(dir, domain.DefaultPolicy())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	svc := New(store, Options{
		Clock:    historyClock{now: time.Date(2026, 8, 26, 13, 0, 0, 0, time.UTC)},
		Notifier: notify.NewMemory(),
	})
	ctx := context.Background()
	base := time.Date(2026, 8, 26, 13, 0, 0, 0, time.UTC)

	for i := 0; i < 10; i++ {
		certID := "aux-" + string(rune('a'+i))
		if _, err := svc.Intake(ctx, domain.IntakeCommand{
			CertificateID: certID,
			AssetID:       "asset-" + certID,
			Technician:    "Li",
			Inspector:     "Wang",
			Method:        "bench",
			Observed:      9.99,
			Expected:      10.00,
			Tolerance:     0.05,
			Unit:          "V",
			ObservedAt:    base.Add(time.Duration(i) * time.Minute),
		}); err != nil {
			t.Fatalf("aux intake: %v", err)
		}
	}

	certID := "cert-main"
	if _, err := svc.Intake(ctx, domain.IntakeCommand{
		CertificateID: certID,
		AssetID:       "asset-main",
		Technician:    "Li",
		Inspector:     "Wang",
		Method:        "bench",
		Observed:      9.98,
		Expected:      10.00,
		Tolerance:     0.05,
		Unit:          "V",
		ObservedAt:    base,
	}); err != nil {
		t.Fatalf("main intake: %v", err)
	}
	if _, err := svc.Review(ctx, domain.ReviewCommand{
		CertificateID: certID,
		Reviewer:      "Wang",
		Approved:      true,
		Reason:        "within tolerance",
		ReviewedAt:    base.Add(5 * time.Minute),
	}); err != nil {
		t.Fatalf("review: %v", err)
	}
	if _, err := svc.Issue(ctx, domain.IssueCommand{
		CertificateID:     certID,
		Issuer:            "Wang",
		CertificateNumber: "CF-2026-0826-099",
		ExpiresAt:         base.Add(45 * 24 * time.Hour),
		IssuedAt:          base.Add(10 * time.Minute),
	}); err != nil {
		t.Fatalf("issue: %v", err)
	}

	report, err := svc.Housekeeping(ctx)
	if err != nil {
		t.Fatalf("housekeeping: %v", err)
	}
	if !report.Compacted {
		t.Fatalf("expected housekeeping to compact the journal")
	}

	reopened, err := storage.NewStore(dir, domain.DefaultPolicy())
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	reopenedSvc := New(reopened, Options{Clock: historyClock{now: base.Add(1 * time.Hour)}, Notifier: notify.NewMemory()})
	timeline, err := reopenedSvc.Timeline(ctx, certID)
	if err != nil {
		t.Fatalf("timeline: %v", err)
	}
	if len(timeline) < 3 {
		t.Fatalf("expected audit trail to survive cleanup, got %d items", len(timeline))
	}
}


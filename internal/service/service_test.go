package service

import (
	"context"
	"testing"
	"time"

	"example.com/certflow/internal/domain"
	"example.com/certflow/internal/notify"
	"example.com/certflow/internal/storage"
)

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

func TestServiceWorkflowProducesStateAndNotifications(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewStore(dir, domain.DefaultPolicy())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	base := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	notifier := notify.NewMemory()
	svc := New(store, Options{Clock: fixedClock{now: base}, Notifier: notifier})

	intake, err := svc.Intake(context.Background(), domain.IntakeCommand{
		CertificateID: "cert-1",
		AssetID:       "asset-1",
		Technician:    "Li",
		Inspector:     "Wang",
		Method:        "bench",
		Observed:      9.98,
		Expected:      10.00,
		Tolerance:     0.05,
		Unit:          "V",
		Notes:         []string{"stable"},
		ObservedAt:    base,
	})
	if err != nil {
		t.Fatalf("intake: %v", err)
	}
	reviewed, err := svc.Review(context.Background(), domain.ReviewCommand{
		CertificateID: intake.ID,
		Reviewer:      "Wang",
		Approved:      true,
		Reason:        "within tolerance",
		ReviewedAt:    base.Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatalf("review: %v", err)
	}
	issued, err := svc.Issue(context.Background(), domain.IssueCommand{
		CertificateID:     reviewed.ID,
		Issuer:            "Wang",
		CertificateNumber: "CF-2026-0826-010",
		ExpiresAt:         base.Add(72 * time.Hour),
		IssuedAt:          base.Add(10 * time.Minute),
	})
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if issued.State != domain.StateIssued {
		t.Fatalf("expected issued state, got %s", issued.State)
	}

	dashboard, err := svc.Dashboard(context.Background())
	if err != nil {
		t.Fatalf("dashboard: %v", err)
	}
	if dashboard.Status != "healthy" {
		t.Fatalf("expected healthy dashboard, got %s", dashboard.Status)
	}
	analytics, err := svc.Analytics(context.Background())
	if err != nil {
		t.Fatalf("analytics: %v", err)
	}
	if analytics.Verdict == "" {
		t.Fatalf("expected analytics verdict")
	}
	readiness, err := svc.Readiness(context.Background())
	if err != nil {
		t.Fatalf("readiness: %v", err)
	}
	if !readiness.Ready {
		t.Fatalf("expected service to be ready")
	}
	if got := len(notifier.Snapshot()); got < 3 {
		t.Fatalf("expected several notifications, got %d", got)
	}
}


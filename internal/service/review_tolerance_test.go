package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/certflow/internal/domain"
	"example.com/certflow/internal/notify"
	"example.com/certflow/internal/storage"
)

type reviewTestClock struct{ now time.Time }

func (c reviewTestClock) Now() time.Time { return c.now }

func TestReviewRejectsApprovalOutsideTolerance(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewStore(dir, domain.DefaultPolicy())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	base := time.Date(2026, 8, 26, 11, 0, 0, 0, time.UTC)
	notifier := notify.NewMemory()
	svc := New(store, Options{Clock: reviewTestClock{now: base}, Notifier: notifier})

	intake, err := svc.Intake(context.Background(), domain.IntakeCommand{
		CertificateID: "cert-2",
		AssetID:       "asset-2",
		Technician:    "Li",
		Inspector:     "Wang",
		Method:        "bench",
		Observed:      10.14,
		Expected:      10.00,
		Tolerance:     0.05,
		Unit:          "V",
		ObservedAt:    base,
	})
	if err != nil {
		t.Fatalf("intake: %v", err)
	}

	_, err = svc.Review(context.Background(), domain.ReviewCommand{
		CertificateID: intake.ID,
		Reviewer:      "Wang",
		Approved:      true,
		Reason:        "within tolerance",
		ReviewedAt:    base.Add(5 * time.Minute),
	})
	if err == nil {
		t.Fatalf("expected approval outside tolerance to fail")
	}
	if !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("expected invalid transition error, got %v", err)
	}

	cert, ok := store.Get(intake.ID)
	if !ok {
		t.Fatalf("expected certificate to remain stored")
	}
	if cert.State != domain.StateUnderReview {
		t.Fatalf("expected certificate to stay under review, got %s", cert.State)
	}

	reopened, err := storage.NewStore(dir, domain.DefaultPolicy())
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	reopenedCert, ok := reopened.Get(intake.ID)
	if !ok {
		t.Fatalf("expected certificate after recovery")
	}
	if reopenedCert.State != domain.StateUnderReview {
		t.Fatalf("expected recovered certificate to stay under review, got %s", reopenedCert.State)
	}

	if got := len(notifier.Snapshot()); got != 1 {
		t.Fatalf("expected only the intake notification, got %d", got)
	}
}

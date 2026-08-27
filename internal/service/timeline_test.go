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

func TestServiceTimelineShowsEventStatesAndExport(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewStore(dir, domain.DefaultPolicy())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	base := time.Date(2026, 8, 26, 13, 0, 0, 0, time.UTC)
	svc := New(store, Options{
		Clock:    fixedClock{now: base},
		Notifier: notify.NewMemory(),
	})

	if _, err := svc.Intake(context.Background(), domain.IntakeCommand{
		CertificateID: "cert-1",
		AssetID:       "asset-1",
		Technician:    "Li",
		Inspector:     "Wang",
		Method:        "bench",
		Observed:      9.98,
		Expected:      10.00,
		Tolerance:     0.05,
		Unit:          "V",
	}); err != nil {
		t.Fatalf("intake: %v", err)
	}
	if _, err := svc.Review(context.Background(), domain.ReviewCommand{
		CertificateID: "cert-1",
		Reviewer:      "Wang",
		Approved:      true,
		Reason:        "within tolerance",
		ReviewedAt:    base.Add(5 * time.Minute),
	}); err != nil {
		t.Fatalf("review: %v", err)
	}
	if _, err := svc.Issue(context.Background(), domain.IssueCommand{
		CertificateID:     "cert-1",
		Issuer:            "Wang",
		CertificateNumber: "CF-2026-0826-010",
		ExpiresAt:         base.Add(72 * time.Hour),
		IssuedAt:          base.Add(10 * time.Minute),
	}); err != nil {
		t.Fatalf("issue: %v", err)
	}
	if _, err := svc.Revoke(context.Background(), domain.RevokeCommand{
		CertificateID: "cert-1",
		Actor:         "Wang",
		Reason:        "withdrawn",
		RevokedAt:     base.Add(15 * time.Minute),
	}); err != nil {
		t.Fatalf("revoke: %v", err)
	}

	lines, err := svc.Timeline(context.Background(), "cert-1")
	if err != nil {
		t.Fatalf("timeline: %v", err)
	}
	wantStates := []string{"under_review", "approved", "issued", "revoked"}
	if len(lines) != len(wantStates) {
		t.Fatalf("expected %d history lines, got %d", len(wantStates), len(lines))
	}
	for i, want := range wantStates {
		if lines[i].State != want {
			t.Fatalf("line %d state: want %s got %s", i, want, lines[i].State)
		}
	}
	if lines[1].Note != "review approved" {
		t.Fatalf("review note: got %q", lines[1].Note)
	}
	if lines[2].Note != "issued as CF-2026-0826-010" {
		t.Fatalf("issue note: got %q", lines[2].Note)
	}
	if lines[3].Note != "revoked" {
		t.Fatalf("revoke note: got %q", lines[3].Note)
	}

	exported, err := svc.Export(context.Background())
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if len(exported.Timeline) != len(wantStates) {
		t.Fatalf("export timeline length: got %d", len(exported.Timeline))
	}
	if exported.Timeline[0].State != "under_review" || exported.Timeline[3].State != "revoked" {
		t.Fatalf("export timeline states were not replayed per event: %#v", exported.Timeline)
	}
}

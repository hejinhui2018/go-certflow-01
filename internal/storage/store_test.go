package storage

import (
	"testing"
	"time"

	"example.com/certflow/internal/domain"
)

func TestStoreRecoveryKeepsCurrentStateAndHistory(t *testing.T) {
	dir := t.TempDir()
	policy := domain.DefaultPolicy()
	store, err := NewStore(dir, policy)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	base := time.Date(2026, 8, 26, 9, 0, 0, 0, time.UTC)

	records := []domain.EventRecord{}
	for i, payload := range []any{
		domain.IntakeCommand{CertificateID: "cert-1", AssetID: "asset-1", Technician: "Li", Inspector: "Wang", Method: "bench", Observed: 9.99, Expected: 10.00, Tolerance: 0.05, Unit: "V", ObservedAt: base},
		domain.ReviewCommand{CertificateID: "cert-1", Reviewer: "Wang", Approved: true, Reason: "ok", ReviewedAt: base.Add(5 * time.Minute)},
		domain.IssueCommand{CertificateID: "cert-1", Issuer: "Wang", CertificateNumber: "CF-001", ExpiresAt: base.Add(72 * time.Hour), IssuedAt: base.Add(10 * time.Minute)},
	} {
		record, err := domain.NewEventRecord(int64(i+1), []domain.EventKind{domain.EventIntake, domain.EventReview, domain.EventIssue}[i], "cert-1", "tester", payload, base.Add(time.Duration(i)*time.Minute))
		if err != nil {
			t.Fatalf("new event record: %v", err)
		}
		records = append(records, record)
	}

	for _, record := range records[:2] {
		if _, err := store.Append(record); err != nil {
			t.Fatalf("append record: %v", err)
		}
	}
	if err := store.Snapshot(); err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if _, err := store.Append(records[2]); err != nil {
		t.Fatalf("append issue: %v", err)
	}

	reopened, err := NewStore(dir, policy)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	cert, ok := reopened.Get("cert-1")
	if !ok {
		t.Fatalf("expected certificate to survive recovery")
	}
	if cert.State != domain.StateIssued {
		t.Fatalf("expected issued state, got %s", cert.State)
	}
	history := reopened.History("cert-1")
	if len(history) != 3 {
		t.Fatalf("expected 3 history records after recovery, got %d", len(history))
	}
	if reopened.LedgerStats().EventCount != 3 {
		t.Fatalf("expected 3 ledger records, got %d", reopened.LedgerStats().EventCount)
	}
}


package domain

import "testing"

func TestValidationAndTransitions(t *testing.T) {
	t.Run("measurement tolerance", func(t *testing.T) {
		m := Measurement{Observed: 10.02, Expected: 10.00, Tolerance: 0.05}
		if !m.WithinTolerance() {
			t.Fatalf("expected measurement to be within tolerance")
		}
	})

	t.Run("intake requires business fields", func(t *testing.T) {
		err := ValidateIntake(IntakeCommand{CertificateID: "cert-1", AssetID: "", Technician: "Li", Inspector: "Wang", Method: "bench", Observed: 1, Expected: 1, Tolerance: 0.1})
		if err == nil {
			t.Fatalf("expected missing asset to fail validation")
		}
	})

	t.Run("approval moves into issuance path", func(t *testing.T) {
		if err := ValidateTransition(StateDraft, StateIssued); err == nil {
			t.Fatalf("expected draft to issued transition to fail")
		}
		if err := ValidateTransition(StateApproved, StateIssued); err != nil {
			t.Fatalf("expected approved to issued transition to pass: %v", err)
		}
	})
}


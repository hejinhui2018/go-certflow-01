package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/certflow/internal/domain"
	"example.com/certflow/internal/notify"
	"example.com/certflow/internal/service"
	"example.com/certflow/internal/storage"
)

type apiClock struct{ now time.Time }

func (c apiClock) Now() time.Time { return c.now }

func TestHTTPAPIEndToEnd(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewStore(dir, domain.DefaultPolicy())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	svc := service.New(store, service.Options{
		Clock:    apiClock{now: time.Date(2026, 8, 26, 11, 0, 0, 0, time.UTC)},
		Notifier: notify.NewMemory(),
	})
	server := New("127.0.0.1:0", svc)
	ts := httptest.NewServer(server.Handler())
	defer ts.Close()

	post := func(path string, payload any) *http.Response {
		body, _ := json.Marshal(payload)
		resp, err := http.Post(ts.URL+path, "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("post %s: %v", path, err)
		}
		return resp
	}

	if resp := post("/intake", intakeRequest{
		CertificateID: "cert-1",
		AssetID:       "asset-1",
		Technician:    "Li",
		Inspector:     "Wang",
		Method:        "bench",
		Observed:      9.98,
		Expected:      10.00,
		Tolerance:     0.05,
		Unit:          "V",
	}); resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected intake to create resource, got %d", resp.StatusCode)
	}
	if resp := post("/review", reviewRequest{CertificateID: "cert-1", Reviewer: "Wang", Approved: true, Reason: "ok"}); resp.StatusCode != http.StatusOK {
		t.Fatalf("expected review success, got %d", resp.StatusCode)
	}
	if resp := post("/issue", issueRequest{CertificateID: "cert-1", Issuer: "Wang", CertificateNumber: "CF-001", ExpiresAt: "2026-08-29T11:00:00Z"}); resp.StatusCode != http.StatusOK {
		t.Fatalf("expected issue success, got %d", resp.StatusCode)
	}

	resp, err := http.Get(ts.URL + "/readyz")
	if err != nil {
		t.Fatalf("readyz: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected readyz success, got %d", resp.StatusCode)
	}
	var decoded readinessResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		t.Fatalf("decode readiness: %v", err)
	}
	if ready, ok := decoded.Readiness.(map[string]any); !ok || ready["ready"] != true {
		t.Fatalf("expected readiness response to mark ready")
	}
}


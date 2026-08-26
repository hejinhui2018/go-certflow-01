package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"example.com/certflow/internal/app"
	"example.com/certflow/internal/domain"
)

func main() {
	dir := filepath.Join(os.TempDir(), "certflow-smoke")
	_ = os.RemoveAll(dir)
	instance, err := app.New(app.Config{DataDir: dir, ListenAddr: "127.0.0.1:0"})
	if err != nil {
		panic(err)
	}
	ctx := context.Background()
	svc := instance.Service()
	now := time.Date(2026, 8, 26, 8, 0, 0, 0, time.UTC)
	intake, err := svc.Intake(ctx, domain.IntakeCommand{
		CertificateID: "cert-smoke-001",
		AssetID:       "asset-17",
		Technician:    "Li",
		Inspector:     "Wang",
		Method:        "bench",
		Observed:      9.98,
		Expected:      10.00,
		Tolerance:     0.05,
		Unit:          "V",
		Notes:         []string{"smoke run"},
		ObservedAt:    now,
	})
	if err != nil {
		panic(err)
	}
	reviewed, err := svc.Review(ctx, domain.ReviewCommand{
		CertificateID: intake.ID,
		Reviewer:      "Zhang",
		Approved:      true,
		Reason:        "within tolerance",
		ReviewedAt:    now.Add(5 * time.Minute),
	})
	if err != nil {
		panic(err)
	}
	issued, err := svc.Issue(ctx, domain.IssueCommand{
		CertificateID:    reviewed.ID,
		Issuer:           "Zhang",
		CertificateNumber: "CF-2026-0826-001",
		ExpiresAt:        now.Add(45 * 24 * time.Hour),
		IssuedAt:         now.Add(10 * time.Minute),
	})
	if err != nil {
		panic(err)
	}
	dashboard, err := svc.Dashboard(ctx)
	if err != nil {
		panic(err)
	}
	analytics, err := svc.Analytics(ctx)
	if err != nil {
		panic(err)
	}
	housekeeping, err := svc.Housekeeping(ctx)
	if err != nil {
		panic(err)
	}
	readiness, err := svc.Readiness(ctx)
	if err != nil {
		panic(err)
	}
	summary, err := svc.Report(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("smoke_ok certificate=%s issued=%s total=%d dashboard=%s analytics=%s compacted=%t ready=%t\n", issued.ID, issued.State, summary.Total, dashboard.Status, analytics.Verdict, housekeeping.Compacted, readiness.Ready)
}

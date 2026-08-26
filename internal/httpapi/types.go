package httpapi

import (
	"example.com/certflow/internal/domain"
	"example.com/certflow/internal/query"
)

type intakeRequest struct {
	CertificateID string   `json:"certificate_id"`
	AssetID       string   `json:"asset_id"`
	Technician    string   `json:"technician"`
	Inspector     string   `json:"inspector"`
	Method        string   `json:"method"`
	Observed      float64  `json:"observed"`
	Expected      float64  `json:"expected"`
	Tolerance     float64  `json:"tolerance"`
	Unit          string   `json:"unit"`
	Notes         []string `json:"notes"`
}

type reviewRequest struct {
	CertificateID string `json:"certificate_id"`
	Reviewer      string `json:"reviewer"`
	Approved      bool   `json:"approved"`
	Reason        string `json:"reason"`
}

type issueRequest struct {
	CertificateID     string `json:"certificate_id"`
	Issuer            string `json:"issuer"`
	CertificateNumber string `json:"certificate_number"`
	ExpiresAt         string `json:"expires_at"`
}

type revokeRequest struct {
	CertificateID string `json:"certificate_id"`
	Actor         string `json:"actor"`
	Reason        string `json:"reason"`
}

type archiveRequest struct {
	CertificateID string `json:"certificate_id"`
	Actor         string `json:"actor"`
	Reason        string `json:"reason"`
}

type certificateResponse struct {
	Certificate domain.Certificate `json:"certificate"`
}

type summaryResponse struct {
	Summary domain.Summary `json:"summary"`
}

type dashboardResponse struct {
	Dashboard query.Dashboard `json:"dashboard"`
}

type analyticsResponse struct {
	Analytics query.Analytics `json:"analytics"`
}

type historyResponse struct {
	Items []query.HistoryLine `json:"items"`
}

type exportResponse struct {
	Document query.ExportDocument `json:"document"`
}

type housekeepingResponse struct {
	Report any `json:"report"`
}

type readinessResponse struct {
	Readiness any `json:"readiness"`
}

type notificationsResponse struct {
	Items []string `json:"items"`
}

type errorResponse struct {
	Error string `json:"error"`
}

package httpapi

import (
	"encoding/json"
	"errors"
	"net/url"
	"net/http"
	"time"

	"example.com/certflow/internal/domain"
)

func decodeBody(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	if errors.Is(err, domain.ErrNotFound) {
		status = http.StatusNotFound
	} else if errors.Is(err, domain.ErrInvalidTransition) {
		status = http.StatusConflict
	}
	writeJSON(w, status, errorResponse{Error: err.Error()})
}

func (s *Server) handleIntake(w http.ResponseWriter, r *http.Request) {
	var req intakeRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, err)
		return
	}
	cert, err := s.service.Intake(r.Context(), domain.IntakeCommand{
		CertificateID: req.CertificateID,
		AssetID:       req.AssetID,
		Technician:    req.Technician,
		Inspector:     req.Inspector,
		Method:        req.Method,
		Observed:      req.Observed,
		Expected:      req.Expected,
		Tolerance:     req.Tolerance,
		Unit:          req.Unit,
		Notes:         req.Notes,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, certificateResponse{Certificate: cert})
}

func (s *Server) handleReview(w http.ResponseWriter, r *http.Request) {
	var req reviewRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, err)
		return
	}
	cert, err := s.service.Review(r.Context(), domain.ReviewCommand{
		CertificateID: req.CertificateID,
		Reviewer:      req.Reviewer,
		Approved:      req.Approved,
		Reason:        req.Reason,
		ReviewedAt:    time.Now().UTC(),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, certificateResponse{Certificate: cert})
}

func (s *Server) handleIssue(w http.ResponseWriter, r *http.Request) {
	var req issueRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, err)
		return
	}
	expiresAt, err := time.Parse(time.RFC3339, req.ExpiresAt)
	if err != nil {
		writeError(w, err)
		return
	}
	cert, err := s.service.Issue(r.Context(), domain.IssueCommand{
		CertificateID:     req.CertificateID,
		Issuer:            req.Issuer,
		CertificateNumber: req.CertificateNumber,
		ExpiresAt:         expiresAt,
		IssuedAt:          time.Now().UTC(),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, certificateResponse{Certificate: cert})
}

func (s *Server) handleRevoke(w http.ResponseWriter, r *http.Request) {
	var req revokeRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, err)
		return
	}
	cert, err := s.service.Revoke(r.Context(), domain.RevokeCommand{
		CertificateID: req.CertificateID,
		Actor:         req.Actor,
		Reason:        req.Reason,
		RevokedAt:     time.Now().UTC(),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, certificateResponse{Certificate: cert})
}

func (s *Server) handleArchive(w http.ResponseWriter, r *http.Request) {
	var req archiveRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, err)
		return
	}
	cert, err := s.service.Archive(r.Context(), domain.ArchiveCommand{
		CertificateID: req.CertificateID,
		Actor:         req.Actor,
		Reason:        req.Reason,
		ArchivedAt:    time.Now().UTC(),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, certificateResponse{Certificate: cert})
}

func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := s.service.Report(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, summaryResponse{Summary: summary})
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	dashboard, err := s.service.Dashboard(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dashboardResponse{Dashboard: dashboard})
}

func (s *Server) handleAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := s.service.Analytics(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, analyticsResponse{Analytics: analytics})
}

func certIDFromQuery(values url.Values) string {
	return values.Get("certificate_id")
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	id := certIDFromQuery(r.URL.Query())
	if id == "" {
		writeError(w, domain.ErrInvalidCommand)
		return
	}
	items, err := s.service.Timeline(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, historyResponse{Items: items})
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	document, err := s.service.Export(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, exportResponse{Document: document})
}

func (s *Server) handleHousekeeping(w http.ResponseWriter, r *http.Request) {
	report, err := s.service.Housekeeping(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, housekeepingResponse{Report: report})
}

func (s *Server) handleReadiness(w http.ResponseWriter, r *http.Request) {
	readiness, err := s.service.Readiness(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, readinessResponse{Readiness: readiness})
}

func (s *Server) handleNotifications(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, notificationsResponse{Items: s.service.Notifications(r.Context())})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

package httpapi

import "net/http"

func registerRoutes(mux *http.ServeMux, s *Server) {
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("POST /intake", s.handleIntake)
	mux.HandleFunc("POST /review", s.handleReview)
	mux.HandleFunc("POST /issue", s.handleIssue)
	mux.HandleFunc("POST /revoke", s.handleRevoke)
	mux.HandleFunc("POST /archive", s.handleArchive)
	mux.HandleFunc("GET /summary", s.handleSummary)
	mux.HandleFunc("GET /dashboard", s.handleDashboard)
	mux.HandleFunc("GET /analytics", s.handleAnalytics)
	mux.HandleFunc("GET /history", s.handleHistory)
	mux.HandleFunc("GET /export", s.handleExport)
	mux.HandleFunc("POST /housekeeping", s.handleHousekeeping)
	mux.HandleFunc("GET /readyz", s.handleReadiness)
	mux.HandleFunc("GET /notifications", s.handleNotifications)
}

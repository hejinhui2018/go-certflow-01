package httpapi

import (
	"context"
	"net/http"
	"time"

	"example.com/certflow/internal/service"
)

type Server struct {
	service *service.Service
	server  *http.Server
	mux     *http.ServeMux
}

func New(addr string, svc *service.Service) *Server {
	mux := http.NewServeMux()
	s := &Server{
		service: svc,
		mux:     mux,
	}
	registerRoutes(mux, s)
	s.server = &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return s
}

func (s *Server) Start(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.server.ListenAndServe()
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.server.Shutdown(shutdownCtx)
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}

func (s *Server) Addr() string {
	if s.server == nil {
		return ""
	}
	return s.server.Addr
}

func (s *Server) Handler() http.Handler {
	if s.mux == nil {
		return http.NewServeMux()
	}
	return s.mux
}

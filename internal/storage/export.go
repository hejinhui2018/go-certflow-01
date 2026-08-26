package storage

import (
	"io"
	"time"

	"example.com/certflow/internal/domain"
)

type ExportState struct {
	GeneratedAt  time.Time             `json:"generated_at"`
	Certificates []domain.Certificate   `json:"certificates"`
	Events       []domain.EventRecord   `json:"events"`
}

func (s *Store) ExportState() ExportState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	certs := make([]domain.Certificate, 0, len(s.certificates))
	for _, cert := range s.certificates {
		certs = append(certs, cert.Clone())
	}
	events := make([]domain.EventRecord, len(s.history))
	copy(events, s.history)
	return ExportState{
		GeneratedAt:  time.Now().UTC(),
		Certificates: certs,
		Events:       events,
	}
}

func (s *Store) WriteExport(w io.Writer) error {
	state := s.ExportState()
	return writeLine(w, state)
}


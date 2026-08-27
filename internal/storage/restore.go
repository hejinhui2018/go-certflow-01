package storage

import (
	"time"

	"example.com/certflow/internal/domain"
)

func (s *Store) Recover() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.certificates = make(map[string]domain.Certificate)
	s.history = nil
	s.lastSequence = 0

	doc, err := s.snapshot.Load()
	if err != nil {
		return err
	}
	for _, cert := range doc.Certificates {
		s.certificates[cert.ID] = cert.Clone()
	}
	if len(doc.History) > 0 {
		s.history = append(s.history, doc.History...)
	}
	s.lastSequence = doc.LastSequence

	records, err := s.journal.ReadAll()
	if err != nil {
		return err
	}
	for _, record := range records {
		if record.Sequence <= s.lastSequence {
			continue
		}
		s.lastSequence = record.Sequence
		if _, err := s.applyLocked(record); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) Snapshot() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	certs := make([]domain.Certificate, 0, len(s.certificates))
	for _, cert := range s.certificates {
		certs = append(certs, cert.Clone())
	}
	history := make([]domain.EventRecord, len(s.history))
	copy(history, s.history)
	doc := snapshotDocument{
		CapturedAt:   time.Now().UTC(),
		LastSequence: s.lastSequence,
		Certificates: certs,
		History:      history,
	}
	return s.snapshot.Save(doc)
}

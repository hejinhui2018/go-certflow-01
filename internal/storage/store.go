package storage

import (
	"fmt"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"example.com/certflow/internal/domain"
)

type Store struct {
	mu           sync.RWMutex
	dir          string
	journal      *Journal
	snapshot     *Snapshot
	policy       domain.Policy
	certificates map[string]domain.Certificate
	history      []domain.EventRecord
	lastSequence int64
}

func NewStore(dir string, policy domain.Policy) (*Store, error) {
	store := &Store{
		dir:          dir,
		journal:      newJournal(filepath.Join(dir, "journal.jsonl")),
		snapshot:     newSnapshot(filepath.Join(dir, "snapshot.json")),
		policy:       policy.Normalize(),
		certificates: make(map[string]domain.Certificate),
	}
	if err := store.Recover(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *Store) Append(record domain.EventRecord) (domain.Certificate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if record.Sequence == 0 {
		s.lastSequence++
		record.Sequence = s.lastSequence
	} else if record.Sequence > s.lastSequence {
		s.lastSequence = record.Sequence
	}

	current := s.certificates[record.CertificateID]
	updated := current.Clone()
	if err := domain.ApplyEvent(&updated, record); err != nil {
		return domain.Certificate{}, err
	}
	if err := s.journal.Append(record); err != nil {
		return domain.Certificate{}, err
	}
	s.certificates[record.CertificateID] = updated
	s.history = append(s.history, record)
	return updated.Clone(), nil
}

func (s *Store) Get(id string) (domain.Certificate, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cert, ok := s.certificates[id]
	if !ok {
		return domain.Certificate{}, false
	}
	return cert.Clone(), true
}

func (s *Store) List() []domain.Certificate {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Certificate, 0, len(s.certificates))
	for _, cert := range s.certificates {
		items = append(items, cert.Clone())
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return items
}

func (s *Store) History(id string) []domain.EventRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []domain.EventRecord
	for _, record := range s.history {
		if record.CertificateID == id {
			out = append(out, record)
		}
	}
	return out
}

func (s *Store) Summary(now time.Time) domain.Summary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	summary := domain.Summary{Total: len(s.certificates), LastUpdated: now.UTC()}
	for _, cert := range s.certificates {
		switch cert.State {
		case domain.StateDraft:
			summary.Draft++
		case domain.StateUnderReview:
			summary.UnderReview++
		case domain.StateApproved:
			summary.Approved++
		case domain.StateIssued:
			summary.Issued++
		case domain.StateRejected:
			summary.Rejected++
		case domain.StateRevoked:
			summary.Revoked++
		case domain.StateArchived:
			summary.Archived++
		}
		if s.policy.ExpiringSoon(cert, now) {
			summary.ExpiringSoon++
		}
		if s.policy.Overdue(cert, now) {
			summary.Overdue++
		}
	}
	return summary
}

func (s *Store) nextSequenceLocked() int64 {
	s.lastSequence++
	return s.lastSequence
}

func (s *Store) applyLocked(record domain.EventRecord) (domain.Certificate, error) {
	current := s.certificates[record.CertificateID]
	updated := current.Clone()
	if err := domain.ApplyEvent(&updated, record); err != nil {
		return domain.Certificate{}, err
	}
	s.certificates[record.CertificateID] = updated
	s.history = append(s.history, record)
	return updated.Clone(), nil
}

func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.certificates)
}

func (s *Store) MustGet(id string) domain.Certificate {
	cert, ok := s.Get(id)
	if !ok {
		panic(fmt.Sprintf("certificate %s not found", id))
	}
	return cert
}


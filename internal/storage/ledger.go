package storage

import (
	"sort"
	"time"

	"example.com/certflow/internal/domain"
)

type LedgerStats struct {
	EventCount int
	KindCounts map[string]int
	FirstAt    time.Time
	LastAt     time.Time
}

func (s *Store) LedgerStats() LedgerStats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	stats := LedgerStats{
		EventCount: len(s.history),
		KindCounts: map[string]int{},
	}
	for _, record := range s.history {
		stats.KindCounts[string(record.Kind)]++
		if stats.FirstAt.IsZero() || record.OccurredAt.Before(stats.FirstAt) {
			stats.FirstAt = record.OccurredAt
		}
		if record.OccurredAt.After(stats.LastAt) {
			stats.LastAt = record.OccurredAt
		}
	}
	if stats.FirstAt.IsZero() {
		stats.FirstAt = time.Now().UTC()
		stats.LastAt = stats.FirstAt
	}
	return stats
}

func (s *Store) RecentEvents(limit int) []domain.EventRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > len(s.history) {
		limit = len(s.history)
	}
	start := len(s.history) - limit
	out := make([]domain.EventRecord, limit)
	copy(out, s.history[start:])
	return out
}

func (s *Store) KindList() []string {
	stats := s.LedgerStats()
	keys := make([]string, 0, len(stats.KindCounts))
	for key := range stats.KindCounts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}


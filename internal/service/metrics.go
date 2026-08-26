package service

import "sync"

type Metrics struct {
	mu       sync.Mutex
	intake   int
	review   int
	issue    int
	revoke   int
	archive  int
	recover  int
}

type MetricsSnapshot struct {
	Intake  int `json:"intake"`
	Review  int `json:"review"`
	Issue   int `json:"issue"`
	Revoke  int `json:"revoke"`
	Archive int `json:"archive"`
	Recover int `json:"recover"`
}

func (m *Metrics) incIntake()  { m.mu.Lock(); m.intake++; m.mu.Unlock() }
func (m *Metrics) incReview()  { m.mu.Lock(); m.review++; m.mu.Unlock() }
func (m *Metrics) incIssue()   { m.mu.Lock(); m.issue++; m.mu.Unlock() }
func (m *Metrics) incRevoke()  { m.mu.Lock(); m.revoke++; m.mu.Unlock() }
func (m *Metrics) incArchive() { m.mu.Lock(); m.archive++; m.mu.Unlock() }
func (m *Metrics) incRecover() { m.mu.Lock(); m.recover++; m.mu.Unlock() }

func (m *Metrics) Snapshot() MetricsSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return MetricsSnapshot{
		Intake:  m.intake,
		Review:  m.review,
		Issue:   m.issue,
		Revoke:  m.revoke,
		Archive: m.archive,
		Recover: m.recover,
	}
}

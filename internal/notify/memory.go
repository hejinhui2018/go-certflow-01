package notify

import "sync"

type Memory struct {
	mu    sync.Mutex
	items []Notification
}

func NewMemory() *Memory {
	return &Memory{}
}

func (m *Memory) Publish(note Notification) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items = append(m.items, note)
}

func (m *Memory) Snapshot() []Notification {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Notification, len(m.items))
	copy(out, m.items)
	return out
}


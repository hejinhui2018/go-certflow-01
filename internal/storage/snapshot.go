package storage

import (
	"os"
	"path/filepath"
	"time"

	"example.com/certflow/internal/domain"
)

type Snapshot struct {
	path string
}

type snapshotDocument struct {
	CapturedAt    time.Time               `json:"captured_at"`
	LastSequence  int64                   `json:"last_sequence"`
	Certificates  []domain.Certificate    `json:"certificates"`
	History       []domain.EventRecord    `json:"history"`
}

func newSnapshot(path string) *Snapshot {
	return &Snapshot{path: path}
}

func (s *Snapshot) Save(doc snapshotDocument) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := encodeJSON(doc)
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, append(data, '\n'), 0o644)
}

func (s *Snapshot) Load() (snapshotDocument, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return snapshotDocument{}, nil
		}
		return snapshotDocument{}, err
	}
	var doc snapshotDocument
	if err := decodeJSON(data, &doc); err != nil {
		return snapshotDocument{}, err
	}
	return doc, nil
}

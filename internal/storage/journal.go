package storage

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"

	"example.com/certflow/internal/domain"
)

type Journal struct {
	path string
}

func newJournal(path string) *Journal {
	return &Journal{path: path}
}

func (j *Journal) Append(record domain.EventRecord) error {
	if err := os.MkdirAll(filepath.Dir(j.path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(j.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	if err := writeLine(file, record); err != nil {
		return err
	}
	return file.Sync()
}

func (j *Journal) ReadAll() ([]domain.EventRecord, error) {
	file, err := os.Open(j.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var records []domain.EventRecord
	for scanner.Scan() {
		raw := append([]byte(nil), scanner.Bytes()...)
		var record domain.EventRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return records, nil
}

func (j *Journal) Truncate() error {
	if err := os.MkdirAll(filepath.Dir(j.path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(j.path, nil, 0o644)
}


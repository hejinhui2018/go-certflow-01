package query

import (
	"encoding/json"
	"time"

	"example.com/certflow/internal/domain"
)

type ExportDocument struct {
	GeneratedAt   time.Time        `json:"generated_at"`
	Summary       domain.Summary   `json:"summary"`
	Certificates  []domain.Certificate `json:"certificates"`
	Timeline      []HistoryLine    `json:"timeline"`
	Warnings      []string         `json:"warnings"`
}

func BuildExport(summary domain.Summary, certificates []domain.Certificate, histories map[string][]HistoryLine, warnings []string, now time.Time) ExportDocument {
	timeline := make([]HistoryLine, 0)
	for _, cert := range certificates {
		if lines, ok := histories[cert.ID]; ok {
			timeline = append(timeline, lines...)
		}
	}
	return ExportDocument{
		GeneratedAt:  now.UTC(),
		Summary:      summary,
		Certificates: certificates,
		Timeline:     timeline,
		Warnings:     append([]string{}, warnings...),
	}
}

func MarshalExport(doc ExportDocument) ([]byte, error) {
	return json.MarshalIndent(doc, "", "  ")
}


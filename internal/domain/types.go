package domain

import "time"

type Measurement struct {
	Observed  float64 `json:"observed"`
	Expected  float64 `json:"expected"`
	Tolerance float64 `json:"tolerance"`
	Unit      string  `json:"unit"`
}

func (m Measurement) Delta() float64 {
	return m.Observed - m.Expected
}

func (m Measurement) WithinTolerance() bool {
	if m.Tolerance < 0 {
		return false
	}
	delta := m.Delta()
	if delta < 0 {
		delta = -delta
	}
	return delta <= m.Tolerance
}

type Certificate struct {
	ID               string       `json:"id"`
	AssetID          string       `json:"asset_id"`
	Technician       string       `json:"technician"`
	Inspector        string       `json:"inspector"`
	Reviewer         string       `json:"reviewer"`
	State            State        `json:"state"`
	Measurement      Measurement  `json:"measurement"`
	Notes            []string     `json:"notes"`
	CertificateNumber string      `json:"certificate_number"`
	Version          int          `json:"version"`
	CreatedAt        time.Time    `json:"created_at"`
	UpdatedAt        time.Time    `json:"updated_at"`
	IssuedAt         time.Time    `json:"issued_at"`
	ExpiresAt        time.Time    `json:"expires_at"`
	RevokedAt        time.Time    `json:"revoked_at"`
	ArchivedAt       time.Time    `json:"archived_at"`
}

func (c Certificate) Clone() Certificate {
	clone := c
	if len(c.Notes) > 0 {
		clone.Notes = append([]string{}, c.Notes...)
	}
	return clone
}

func (c *Certificate) Touch(at time.Time) {
	if c.CreatedAt.IsZero() {
		c.CreatedAt = at
	}
	c.UpdatedAt = at
	c.Version++
}

func (c *Certificate) AddNote(note string) {
	if note == "" {
		return
	}
	c.Notes = append(c.Notes, note)
}

type Summary struct {
	Total        int       `json:"total"`
	Draft        int       `json:"draft"`
	UnderReview  int       `json:"under_review"`
	Approved     int       `json:"approved"`
	Issued       int       `json:"issued"`
	Rejected     int       `json:"rejected"`
	Revoked      int       `json:"revoked"`
	Archived     int       `json:"archived"`
	ExpiringSoon int       `json:"expiring_soon"`
	Overdue      int       `json:"overdue"`
	LastUpdated  time.Time `json:"last_updated"`
}

type IntakeCommand struct {
	CertificateID string
	AssetID       string
	Technician    string
	Inspector     string
	Method        string
	Observed      float64
	Expected      float64
	Tolerance     float64
	Unit          string
	Notes         []string
	ObservedAt    time.Time
}

type ReviewCommand struct {
	CertificateID string
	Reviewer      string
	Approved      bool
	Reason        string
	ReviewedAt    time.Time
}

type IssueCommand struct {
	CertificateID     string
	Issuer            string
	CertificateNumber string
	ExpiresAt         time.Time
	IssuedAt          time.Time
}

type RevokeCommand struct {
	CertificateID string
	Actor         string
	Reason        string
	RevokedAt     time.Time
}

type ArchiveCommand struct {
	CertificateID string
	Actor         string
	Reason        string
	ArchivedAt    time.Time
}


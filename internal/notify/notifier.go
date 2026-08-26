package notify

import "time"

type Notification struct {
	Kind          string    `json:"kind"`
	CertificateID string    `json:"certificate_id"`
	Message       string    `json:"message"`
	At            time.Time `json:"at"`
}

type Notifier interface {
	Publish(Notification)
	Snapshot() []Notification
}


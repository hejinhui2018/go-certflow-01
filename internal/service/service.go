package service

import (
	"context"
	"time"

	"example.com/certflow/internal/domain"
	"example.com/certflow/internal/notify"
	"example.com/certflow/internal/storage"
)

type Clock interface {
	Now() time.Time
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now().UTC() }

type Service struct {
	store    *storage.Store
	policy   domain.Policy
	notifier notify.Notifier
	clock    Clock
	metrics  *Metrics
}

type Options struct {
	Policy   domain.Policy
	Notifier notify.Notifier
	Clock    Clock
}

func New(store *storage.Store, opts Options) *Service {
	policy := opts.Policy.Normalize()
	if opts.Clock == nil {
		opts.Clock = systemClock{}
	}
	if opts.Notifier == nil {
		opts.Notifier = notify.NewMemory()
	}
	return &Service{
		store:    store,
		policy:   policy,
		notifier: opts.Notifier,
		clock:    opts.Clock,
		metrics:  &Metrics{},
	}
}

func (s *Service) now() time.Time {
	return s.clock.Now().UTC()
}

func (s *Service) Get(ctx context.Context, id string) (domain.Certificate, error) {
	_ = ctx
	cert, ok := s.store.Get(id)
	if !ok {
		return domain.Certificate{}, domain.ErrNotFound
	}
	return cert, nil
}

func (s *Service) List(ctx context.Context) ([]domain.Certificate, error) {
	_ = ctx
	return s.store.List(), nil
}

func (s *Service) History(ctx context.Context, id string) ([]domain.EventRecord, error) {
	_ = ctx
	return s.store.History(id), nil
}

func (s *Service) Metrics() MetricsSnapshot {
	return s.metrics.Snapshot()
}

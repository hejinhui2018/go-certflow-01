package app

import (
	"context"
	"fmt"

	"example.com/certflow/internal/config"
	"example.com/certflow/internal/domain"
	"example.com/certflow/internal/httpapi"
	"example.com/certflow/internal/notify"
	"example.com/certflow/internal/service"
	"example.com/certflow/internal/storage"
)

type Config = config.Config

type App struct {
	cfg    Config
	store  *storage.Store
	svc    *service.Service
	server *httpapi.Server
}

func New(cfg Config) (*App, error) {
	store, err := storage.NewStore(cfg.DataDir, domain.DefaultPolicy())
	if err != nil {
		return nil, err
	}
	notifier := notify.NewMemory()
	svc := service.New(store, service.Options{
		Policy:   domain.DefaultPolicy(),
		Notifier: notifier,
	})
	server := httpapi.New(cfg.ListenAddr, svc)
	return &App{cfg: cfg, store: store, svc: svc, server: server}, nil
}

func NewFromFlags(args []string) (*App, error) {
	cfg, err := config.FromArgs(args)
	if err != nil {
		return nil, err
	}
	return New(cfg)
}

func (a *App) Service() *service.Service {
	return a.svc
}

func (a *App) Start(ctx context.Context) error {
	if a.server == nil {
		return fmt.Errorf("server not initialised")
	}
	return a.server.Start(ctx)
}

func (a *App) Store() *storage.Store {
	return a.store
}


package service

import (
	"idempotencyservice/internal/config"
	"idempotencyservice/internal/store"
	"idempotencyservice/pkg/logger"
)

type Service struct {
	store store.Store
	log   *logger.Logger
	cfg   *config.Config
}

func New(st store.Store, log *logger.Logger, cfg *config.Config) *Service {
	return &Service{store: st, log: log, cfg: cfg}
}

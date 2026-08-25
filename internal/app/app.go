// Package app 负责依赖装配。
package app

import (
	"context"
	"net/http"

	"idempotencyservice/internal/config"
	"idempotencyservice/internal/handler"
	"idempotencyservice/internal/service"
	"idempotencyservice/internal/store"
	"idempotencyservice/pkg/logger"
)

type App struct {
	server  *handler.Server
	cleanup *service.CleanupRuntime
}

func New(cfg *config.Config, log *logger.Logger) (*App, error) {
	st := store.NewMemoryStore()
	svc := service.New(st, log, cfg)
	server := handler.NewServer(svc, log, cfg)
	cleanup := service.NewCleanupRuntime(&store.CleanupWorker{})
	log.Infof("应用装配完成，配置：%s", cfg.String())
	return &App{server: server, cleanup: cleanup}, nil
}

func (a *App) Routes() http.Handler { return a.server.Routes() }

// StartCleanup 启动后台清理 worker，其生命周期绑定到 ctx。
// ctx 被取消（请求超时 / 服务关闭）会传递到后台 goroutine，使其尽快退出。
func (a *App) StartCleanup(ctx context.Context) { a.cleanup.Start(ctx) }

// Shutdown 停止后台清理 worker 并等待其退出，确保关闭流程快速、干净地结束。
func (a *App) Shutdown() { a.cleanup.Stop() }

package service

import (
	"context"

	"idempotencyservice/internal/store"
)

type CleanupRuntime struct {
	worker    *store.CleanupWorker
	ticks     chan struct{}
	processed chan struct{}
	done      chan struct{}
}

func NewCleanupRuntime(worker *store.CleanupWorker) *CleanupRuntime {
	return &CleanupRuntime{worker: worker, ticks: make(chan struct{}, 4), processed: make(chan struct{}, 4), done: make(chan struct{})}
}

func (r *CleanupRuntime) Start(ctx context.Context) {
	go r.worker.Run(context.Background(), r.ticks, r.processed, r.done)
}
func (r *CleanupRuntime) Tick()                      { r.ticks <- struct{}{} }
func (r *CleanupRuntime) Processed() <-chan struct{} { return r.processed }
func (r *CleanupRuntime) Done() <-chan struct{}      { return r.done }
func (r *CleanupRuntime) CloseInput()                { close(r.ticks) }

package store

import (
	"context"
	"sync"
)

type CleanupWorker struct {
	mu    sync.Mutex
	calls int
}

func (w *CleanupWorker) Run(ctx context.Context, ticks <-chan struct{}, processed chan<- struct{}, done chan<- struct{}) {
	defer close(done)
	for range ticks {
		w.mu.Lock()
		w.calls++
		w.mu.Unlock()
		processed <- struct{}{}
	}
}

func (w *CleanupWorker) Calls() int { w.mu.Lock(); defer w.mu.Unlock(); return w.calls }

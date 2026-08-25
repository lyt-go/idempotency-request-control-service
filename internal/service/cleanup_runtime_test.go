package service_test

import (
	"context"
	"testing"
	"time"

	"idempotencyservice/internal/service"
	"idempotencyservice/internal/store"
)

func TestWorkerHaltsAfterDeadline(t *testing.T) {
	worker := &store.CleanupWorker{}
	runtime := service.NewCleanupRuntime(worker)
	ctx, cancel := context.WithCancel(context.Background())
	runtime.Start(ctx)
	runtime.Tick()
	select {
	case <-runtime.Processed():
	case <-time.After(100 * time.Millisecond):
		t.Fatal("initial cleanup tick should be processed")
	}
	cancel()
	select {
	case <-runtime.Done():
	case <-time.After(100 * time.Millisecond):
		t.Error("canceled cleanup should stop before shutdown timeout")
	}
	runtime.Tick()
	time.Sleep(10 * time.Millisecond)
	if calls := worker.Calls(); calls != 1 {
		t.Errorf("cleanup calls must stop growing after request cancellation, got %d", calls)
	}
	select {
	case <-runtime.Done():
	default:
		runtime.CloseInput()
		<-runtime.Done()
	}
}

package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"idempotencyservice/internal/service"
	"idempotencyservice/internal/store"
)

func TestRejectedDispatchEndsResultStream(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	collector := service.RequestCollector{}
	_, err := collector.Collect(ctx, []string{"accepted", "reject", "later"})
	if !errors.Is(err, store.ErrRequestRejected) {
		t.Fatalf("rejected dispatch should return its rejection instead of waiting for timeout, got %v", err)
	}
}

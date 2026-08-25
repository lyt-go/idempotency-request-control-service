package service_test

import (
	"errors"
	"testing"

	"idempotencyservice/internal/service"
	"idempotencyservice/internal/store"
)

func TestRetryDecisionPreservesErrorClassAndSideEffects(t *testing.T) {
	rejectedAdapter := store.NewDownstreamAdapter(store.ErrRejected)
	rejectedWriter := service.NewRetryingWriter(rejectedAdapter)
	if err := rejectedWriter.Write(); !errors.Is(err, store.ErrRejected) {
		t.Errorf("business rejection should remain recognizable to the caller, got %v", err)
	}
	if rejectedAdapter.Calls() != 1 || rejectedWriter.Effects() != 0 {
		t.Errorf("business rejection must not retry or publish a side effect, calls=%d effects=%d", rejectedAdapter.Calls(), rejectedWriter.Effects())
	}
	temporaryAdapter := store.NewDownstreamAdapter(store.ErrTemporary, nil)
	temporaryWriter := service.NewRetryingWriter(temporaryAdapter)
	if err := temporaryWriter.Write(); err != nil {
		t.Fatalf("temporary failure followed by success should complete, got %v", err)
	}
	if temporaryAdapter.Calls() != 2 || temporaryWriter.Effects() != 1 {
		t.Fatalf("temporary retry should call twice and publish once, calls=%d effects=%d", temporaryAdapter.Calls(), temporaryWriter.Effects())
	}
}

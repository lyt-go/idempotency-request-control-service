package service_test

import (
	"testing"

	"idempotencyservice/internal/service"
	"idempotencyservice/internal/store"
)

func TestQueuedOverviewUsesImmutableSnapshot(t *testing.T) {
	source := store.NewStatsSnapshotStore()
	source.Set("accepted", 3)
	snapshot := source.Snapshot()
	collector := &service.AsyncStats{}
	collector.Queue(snapshot)
	source.Set("accepted", 9)
	if total := collector.Total(); total != 3 {
		t.Errorf("queued overview must retain the captured total 3 after store update, got %d", total)
	}
	snapshot[0].Value = 17
	if total := collector.Total(); total != 3 {
		t.Fatalf("caller mutation must not alter the background overview total, got %d", total)
	}
}

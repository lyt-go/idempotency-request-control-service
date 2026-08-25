package service

import "idempotencyservice/internal/store"

type AsyncStats struct{ queued []*store.StatsRecord }

func (a *AsyncStats) Queue(records []*store.StatsRecord) { a.queued = records }

func (a *AsyncStats) Total() int {
	total := 0
	for _, record := range a.queued {
		total += record.Value
	}
	return total
}

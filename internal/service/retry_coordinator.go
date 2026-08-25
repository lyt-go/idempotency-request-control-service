package service

import (
	"fmt"

	"idempotencyservice/internal/store"
)

type RetryCoordinator struct {
	journal *store.AttemptJournal
}

func NewRetryCoordinator(journal *store.AttemptJournal) *RetryCoordinator {
	return &RetryCoordinator{journal: journal}
}

func (c *RetryCoordinator) Replay(key string) (store.AttemptState, int) {
	c.journal.Execute(fmt.Sprintf("%s-%d", key, 1), key, 1, "failed")
	c.journal.Execute(fmt.Sprintf("%s-%d", key, 2), key, 2, "completed")
	c.journal.Apply(key, 1, "processing")
	return c.journal.Result(key)
}

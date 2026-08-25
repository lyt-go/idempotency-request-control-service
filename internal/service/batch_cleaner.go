package service

import "idempotencyservice/internal/store"

type BatchCleaner struct{ pool *store.LeasePool }

func NewBatchCleaner(pool *store.LeasePool) *BatchCleaner { return &BatchCleaner{pool: pool} }

func (c *BatchCleaner) Clean(keys []string) error {
	for range keys {
		lease, err := c.pool.Acquire()
		if err != nil {
			return err
		}
		defer lease.Close()
	}
	return nil
}

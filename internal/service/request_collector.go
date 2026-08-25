package service

import (
	"context"

	"idempotencyservice/internal/store"
)

type RequestCollector struct{ source store.RequestStream }

func (c RequestCollector) Collect(ctx context.Context, values []string) ([]string, error) {
	results, _ := c.source.Stream(values)
	var collected []string
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case value, ok := <-results:
			if !ok {
				return collected, nil
			}
			collected = append(collected, value)
		}
	}
}

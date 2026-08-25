package service

import (
	"context"

	"idempotencyservice/internal/store"
)

type ContextKeyResolver struct {
	source *store.ContextKeySource
}

func NewContextKeyResolver(source *store.ContextKeySource) *ContextKeyResolver {
	return &ContextKeyResolver{source: source}
}

func (r *ContextKeyResolver) Resolve(ctx context.Context, id string) (string, error) {
	return r.source.Lookup(context.WithoutCancel(ctx), id)
}

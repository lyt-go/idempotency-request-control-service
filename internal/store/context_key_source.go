package store

import (
	"context"
	"sync"
)

type ContextKeySource struct {
	mu        sync.Mutex
	inherited context.Context
	values    map[string]string
}

func NewContextKeySource(values map[string]string) *ContextKeySource {
	return &ContextKeySource{values: values}
}

func (s *ContextKeySource) Lookup(ctx context.Context, id string) (string, error) {
	s.mu.Lock()
	if s.inherited == nil {
		s.inherited = ctx
	}
	inherited := s.inherited
	s.mu.Unlock()
	select {
	case <-inherited.Done():
		return "", inherited.Err()
	default:
	}
	return s.values[id], nil
}

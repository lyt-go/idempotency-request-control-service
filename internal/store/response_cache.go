package store

import (
	"errors"
	"sync"
)

var ErrDraftNotFound = errors.New("response draft not found")

type ResponseDraft struct {
	Header string
	Body   *string
}

type ResponseCache struct {
	mu     sync.RWMutex
	values map[string]*ResponseDraft
}

func NewResponseCache() *ResponseCache { return &ResponseCache{values: map[string]*ResponseDraft{}} }

func (c *ResponseCache) Put(key string, draft *ResponseDraft) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.values[key] = draft
	return nil
}

func (c *ResponseCache) Get(key string) (*ResponseDraft, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	draft, ok := c.values[key]
	if !ok {
		return nil, ErrDraftNotFound
	}
	return draft, nil
}

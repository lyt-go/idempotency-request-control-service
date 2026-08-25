package store

import (
	"sync"

	"idempotencyservice/internal/model"
)

type MemoryStore struct {
	mu           sync.RWMutex
	keys         map[string]*model.Key
	requests     map[string]*model.Request
	dedupRules   map[string]*model.DedupRule
	cacheEntries map[string]*model.CacheEntry
	policies     map[string]*model.Policy
	cleanupJobs  map[string]*model.CleanupJob
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		keys:         make(map[string]*model.Key),
		requests:     make(map[string]*model.Request),
		dedupRules:   make(map[string]*model.DedupRule),
		cacheEntries: make(map[string]*model.CacheEntry),
		policies:     make(map[string]*model.Policy),
		cleanupJobs:  make(map[string]*model.CleanupJob),
	}
}

var _ Store = (*MemoryStore)(nil)

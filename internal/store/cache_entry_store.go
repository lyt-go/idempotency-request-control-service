package store

import (
	"idempotencyservice/internal/model"
)

func (s *MemoryStore) CreateCacheEntry(x *model.CacheEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.cacheEntries {
		if exist.Key == x.Key {
			return ErrConflict
		}
	}
	s.cacheEntries[x.ID] = x
	return nil
}

func (s *MemoryStore) GetCacheEntry(id string) (*model.CacheEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.cacheEntries[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetCacheEntryByKey(v string) (*model.CacheEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.cacheEntries {
		if x.Key == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListCacheEntrys() []*model.CacheEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.CacheEntry, 0, len(s.cacheEntries))
	for _, x := range s.cacheEntries {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateCacheEntry(x *model.CacheEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cacheEntries[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.cacheEntries {
		if exist.ID != x.ID && exist.Key == x.Key {
			return ErrConflict
		}
	}
	s.cacheEntries[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteCacheEntry(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cacheEntries[id]; !ok {
		return ErrNotFound
	}
	delete(s.cacheEntries, id)
	return nil
}

package store

import (
	"idempotencyservice/internal/model"
)

func (s *MemoryStore) CreateKey(x *model.Key) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.keys {
		if exist.Key == x.Key {
			return ErrConflict
		}
	}
	s.keys[x.ID] = x
	return nil
}

func (s *MemoryStore) GetKey(id string) (*model.Key, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.keys[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetKeyByKey(v string) (*model.Key, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.keys {
		if x.Key == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListKeys() []*model.Key {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Key, 0, len(s.keys))
	for _, x := range s.keys {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateKey(x *model.Key) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.keys[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.keys {
		if exist.ID != x.ID && exist.Key == x.Key {
			return ErrConflict
		}
	}
	s.keys[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteKey(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.keys[id]; !ok {
		return ErrNotFound
	}
	delete(s.keys, id)
	return nil
}

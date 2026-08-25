package store

import (
	"idempotencyservice/internal/model"
)

func (s *MemoryStore) CreateRequest(x *model.Request) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests[x.ID] = x
	return nil
}

func (s *MemoryStore) GetRequest(id string) (*model.Request, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.requests[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListRequests() []*model.Request {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Request, 0, len(s.requests))
	for _, x := range s.requests {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) DeleteRequest(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.requests[id]; !ok {
		return ErrNotFound
	}
	delete(s.requests, id)
	return nil
}

package store

import (
	"idempotencyservice/internal/model"
)

func (s *MemoryStore) CreatePolicy(x *model.Policy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.policies {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.policies[x.ID] = x
	return nil
}

func (s *MemoryStore) GetPolicy(id string) (*model.Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.policies[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetPolicyByName(v string) (*model.Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.policies {
		if x.Name == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListPolicys() []*model.Policy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Policy, 0, len(s.policies))
	for _, x := range s.policies {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdatePolicy(x *model.Policy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.policies[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.policies {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.policies[x.ID] = x
	return nil
}

func (s *MemoryStore) DeletePolicy(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.policies[id]; !ok {
		return ErrNotFound
	}
	delete(s.policies, id)
	return nil
}

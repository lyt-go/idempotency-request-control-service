package store

import (
	"idempotencyservice/internal/model"
)

func (s *MemoryStore) CreateDedupRule(x *model.DedupRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.dedupRules {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.dedupRules[x.ID] = x
	return nil
}

func (s *MemoryStore) GetDedupRule(id string) (*model.DedupRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.dedupRules[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetDedupRuleByName(v string) (*model.DedupRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.dedupRules {
		if x.Name == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListDedupRules() []*model.DedupRule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.DedupRule, 0, len(s.dedupRules))
	for _, x := range s.dedupRules {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateDedupRule(x *model.DedupRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.dedupRules[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.dedupRules {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.dedupRules[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteDedupRule(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.dedupRules[id]; !ok {
		return ErrNotFound
	}
	delete(s.dedupRules, id)
	return nil
}

package store

import (
	"idempotencyservice/internal/model"
)

func (s *MemoryStore) CreateCleanupJob(x *model.CleanupJob) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.cleanupJobs {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.cleanupJobs[x.ID] = x
	return nil
}

func (s *MemoryStore) GetCleanupJob(id string) (*model.CleanupJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.cleanupJobs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetCleanupJobByName(v string) (*model.CleanupJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.cleanupJobs {
		if x.Name == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListCleanupJobs() []*model.CleanupJob {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.CleanupJob, 0, len(s.cleanupJobs))
	for _, x := range s.cleanupJobs {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateCleanupJob(x *model.CleanupJob) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cleanupJobs[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.cleanupJobs {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.cleanupJobs[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteCleanupJob(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cleanupJobs[id]; !ok {
		return ErrNotFound
	}
	delete(s.cleanupJobs, id)
	return nil
}

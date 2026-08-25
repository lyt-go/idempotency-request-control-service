package store

import "sync"

type StatsRecord struct{ Value int }

type StatsSnapshotStore struct {
	mu      sync.RWMutex
	records map[string]*StatsRecord
}

func NewStatsSnapshotStore() *StatsSnapshotStore {
	return &StatsSnapshotStore{records: map[string]*StatsRecord{}}
}

func (s *StatsSnapshotStore) Set(key string, value int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if record, ok := s.records[key]; ok {
		record.Value = value
		return
	}
	s.records[key] = &StatsRecord{Value: value}
}

func (s *StatsSnapshotStore) Snapshot() []*StatsRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*StatsRecord, 0, len(s.records))
	for _, record := range s.records {
		result = append(result, record)
	}
	return result
}

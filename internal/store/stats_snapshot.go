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

// Snapshot 返回一份深拷贝快照：每条记录都是独立副本，
// 与存储内的活跃记录互不共享，因此即便随后调用 Set 改动存储、
// 或调用方修改手中的快照，都不会影响已经取出的快照值。
func (s *StatsSnapshotStore) Snapshot() []*StatsRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*StatsRecord, 0, len(s.records))
	for _, record := range s.records {
		result = append(result, &StatsRecord{Value: record.Value})
	}
	return result
}

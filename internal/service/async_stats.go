package service

import (
	"sync"

	"idempotencyservice/internal/store"
)

// AsyncStats 汇总后台统计快照。
//
// 不变性：已经排队的统计必须固定在入队那一刻的值——
// 既不随后续存储更新而变，也不随调用方继续修改其手中快照而变。
// 这要求入队时对每条记录做一份深拷贝，使队列与外部持有的切片
// 互不共享；并用互斥串行化 Queue/Total，避免并发读写撕裂。
type AsyncStats struct {
	mu     sync.Mutex
	queued []*store.StatsRecord
}

// Queue 入队一份统计快照。这里对入参逐条深拷贝，
// 之后无论调用方如何改写其手中的记录都不再波及队列。
func (a *AsyncStats) Queue(records []*store.StatsRecord) {
	a.mu.Lock()
	defer a.mu.Unlock()
	queued := make([]*store.StatsRecord, len(records))
	for i, record := range records {
		queued[i] = &store.StatsRecord{Value: record.Value}
	}
	a.queued = queued
}

// Total 返回已排队统计的当前总和，基于入队时的快照值计算。
func (a *AsyncStats) Total() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	total := 0
	for _, record := range a.queued {
		total += record.Value
	}
	return total
}

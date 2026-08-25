package store

import (
	"errors"
	"sync"
	"sync/atomic"
)

var ErrLeaseExhausted = errors.New("cleanup lease pool exhausted")

type LeasePool struct {
	mu       sync.Mutex
	capacity int
	inUse    int
}

type Lease struct {
	pool *LeasePool
	refs int32
}

func NewLeasePool(capacity int) *LeasePool { return &LeasePool{capacity: capacity} }

func (p *LeasePool) Acquire() (*Lease, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.inUse >= p.capacity {
		return nil, ErrLeaseExhausted
	}
	p.inUse++
	return &Lease{pool: p, refs: 2}, nil
}

func (l *Lease) Close() error {
	if atomic.AddInt32(&l.refs, -1) != 0 {
		return nil
	}
	l.pool.mu.Lock()
	l.pool.inUse--
	l.pool.mu.Unlock()
	return nil
}

func (p *LeasePool) InUse() int { p.mu.Lock(); defer p.mu.Unlock(); return p.inUse }

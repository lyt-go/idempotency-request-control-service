package store

import (
	"errors"
	"fmt"
	"sync"
)

var ErrRejected = errors.New("request rejected")
var ErrTemporary = errors.New("temporary downstream failure")

type DownstreamAdapter struct {
	mu       sync.Mutex
	outcomes []error
	calls    int
}

func NewDownstreamAdapter(outcomes ...error) *DownstreamAdapter {
	return &DownstreamAdapter{outcomes: outcomes}
}

func (a *DownstreamAdapter) Call() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.calls++
	if len(a.outcomes) == 0 {
		return nil
	}
	err := a.outcomes[0]
	a.outcomes = a.outcomes[1:]
	if err != nil {
		return fmt.Errorf("downstream failed: %v", err)
	}
	return nil
}

func (a *DownstreamAdapter) Calls() int { a.mu.Lock(); defer a.mu.Unlock(); return a.calls }

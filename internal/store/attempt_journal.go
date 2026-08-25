package store

import "sync"

type AttemptState struct {
	Version int
	Status  string
}

type AttemptJournal struct {
	mu         sync.Mutex
	operations map[string]struct{}
	states     map[string]AttemptState
}

func NewAttemptJournal() *AttemptJournal {
	return &AttemptJournal{operations: map[string]struct{}{}, states: map[string]AttemptState{}}
}

func (l *AttemptJournal) Execute(operationID, key string, version int, status string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.operations[operationID] = struct{}{}
	l.states[key] = AttemptState{Version: version, Status: status}
}

func (l *AttemptJournal) Apply(key string, version int, status string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.states[key] = AttemptState{Version: version, Status: status}
}

func (l *AttemptJournal) Result(key string) (AttemptState, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.states[key], len(l.operations)
}

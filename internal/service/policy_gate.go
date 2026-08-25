package service

import (
	"fmt"
	"sync"

	"idempotencyservice/internal/store"
)

type PolicyGate struct {
	mu       sync.Mutex
	registry *store.PolicyRegistry
	accepted map[string]bool
}

func NewPolicyGate(registry *store.PolicyRegistry) *PolicyGate {
	return &PolicyGate{registry: registry, accepted: map[string]bool{}}
}

func (g *PolicyGate) Check(requestID, policy, value string) (err error) {
	g.mu.Lock()
	if g.accepted[requestID] {
		g.mu.Unlock()
		return nil
	}
	g.accepted[requestID] = true
	g.mu.Unlock()
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("policy check failed: %v", recovered)
		}
	}()
	validator := g.registry.Validator(policy)
	if validator != nil {
		return validator.Validate(value)
	}
	return store.ErrPolicyMissing
}

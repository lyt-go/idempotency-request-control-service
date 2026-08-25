package store

import (
	"errors"
	"strings"
	"sync"
)

var ErrPolicyMissing = errors.New("policy validator missing")

type PolicyValidator interface{ Validate(string) error }

type PrefixValidator struct{ Prefix string }

func (v *PrefixValidator) Validate(value string) error {
	if !strings.HasPrefix(value, v.Prefix) {
		return errors.New("policy rejected value")
	}
	return nil
}

type PolicyRegistry struct {
	mu     sync.RWMutex
	values map[string]*PrefixValidator
}

func NewPolicyRegistry() *PolicyRegistry {
	return &PolicyRegistry{values: map[string]*PrefixValidator{}}
}

func (r *PolicyRegistry) Set(name, prefix string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.values[name] = &PrefixValidator{Prefix: prefix}
}

func (r *PolicyRegistry) Validator(name string) PolicyValidator {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if validator, ok := r.values[name]; ok {
		return validator
	}
	var missing *PrefixValidator
	return missing
}

// Policy 领域模型（幂等策略）。
package model

import (
	"strings"
	"time"
)

const (
	PolicyStatusEnabled  = "enabled"
	PolicyStatusDisabled = "disabled"
	PolicyActionReject   = "reject"
	PolicyActionReplay   = "replay"
	PolicyActionDedupe   = "dedupe"
)

type Policy struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Scope     string    `json:"scope"`
	Action    string    `json:"action"`
	Priority  int       `json:"priority"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Policy) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "策略名不能为空")
	}
	x.Scope = strings.TrimSpace(x.Scope)
	x.Action = strings.TrimSpace(x.Action)
	if x.Action == "" {
		return NewValidationError("action", "动作不能为空")
	}
	if x.Action != "" {
		switch x.Action {
		case "reject", "replay", "dedupe":
		default:
			return NewValidationError("action", "动作不合法")
		}
	}
	if x.Priority <= 0 {
		return NewValidationError("priority", "优先级必须为正数")
	}
	if x.Status == "" {
		x.Status = PolicyStatusEnabled
	}
	if !PolicyValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func PolicyValidStatus(s string) bool {
	switch s {
	case "enabled", "disabled":
		return true
	default:
		return false
	}
}

var policyTransitions = map[string]map[string]bool{
	PolicyStatusEnabled:  {"disabled": true},
	PolicyStatusDisabled: {"enabled": true},
}

func PolicyCanTransition(from, to string) bool {
	if m, ok := policyTransitions[from]; ok {
		return m[to]
	}
	return false
}

type PolicyFilter struct {
	Action string
	Status string
}

func (f PolicyFilter) Match(x *Policy) bool {
	if f.Action != "" && x.Action != f.Action {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}

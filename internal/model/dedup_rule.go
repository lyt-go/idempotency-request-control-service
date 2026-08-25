// DedupRule 领域模型（去重规则）。
package model

import (
	"strings"
	"time"
)

const (
	DedupRuleStatusEnabled  = "enabled"
	DedupRuleStatusDisabled = "disabled"
	DedupRuleMethodExact    = "exact"
	DedupRuleMethodHash     = "hash"
	DedupRuleMethodPrefix   = "prefix"
)

type DedupRule struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Field     string    `json:"field"`
	WindowSec int       `json:"window_sec"`
	Method    string    `json:"method"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *DedupRule) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "规则名不能为空")
	}
	x.Field = strings.TrimSpace(x.Field)
	if x.Field == "" {
		return NewValidationError("field", "去重字段不能为空")
	}
	if x.WindowSec <= 0 {
		return NewValidationError("window_sec", "窗口秒数必须为正数")
	}
	x.Method = strings.TrimSpace(x.Method)
	if x.Method == "" {
		return NewValidationError("method", "方法不能为空")
	}
	if x.Method != "" {
		switch x.Method {
		case "exact", "hash", "prefix":
		default:
			return NewValidationError("method", "方法不合法")
		}
	}
	if x.Status == "" {
		x.Status = DedupRuleStatusEnabled
	}
	if !DedupRuleValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func DedupRuleValidStatus(s string) bool {
	switch s {
	case "enabled", "disabled":
		return true
	default:
		return false
	}
}

var dedup_ruleTransitions = map[string]map[string]bool{
	DedupRuleStatusEnabled:  {"disabled": true},
	DedupRuleStatusDisabled: {"enabled": true},
}

func DedupRuleCanTransition(from, to string) bool {
	if m, ok := dedup_ruleTransitions[from]; ok {
		return m[to]
	}
	return false
}

type DedupRuleFilter struct {
	Method string
	Status string
}

func (f DedupRuleFilter) Match(x *DedupRule) bool {
	if f.Method != "" && x.Method != f.Method {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}

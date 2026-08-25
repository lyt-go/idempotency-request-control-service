// Key 领域模型（幂等键）。
package model

import (
	"strings"
	"time"
)

const (
	KeyStatusPending   = "pending"
	KeyStatusCompleted = "completed"
	KeyStatusExpired   = "expired"
)

type Key struct {
	ID         string    `json:"id"`
	Key        string    `json:"key"`
	Owner      string    `json:"owner"`
	Scope      string    `json:"scope"`
	TTLSeconds int       `json:"ttl_seconds"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (x *Key) Validate() error {
	x.Key = strings.TrimSpace(x.Key)
	if x.Key == "" {
		return NewValidationError("key", "幂等键不能为空")
	}
	x.Owner = strings.TrimSpace(x.Owner)
	if x.Owner == "" {
		return NewValidationError("owner", "归属方不能为空")
	}
	x.Scope = strings.TrimSpace(x.Scope)
	if x.TTLSeconds <= 0 {
		return NewValidationError("ttl_seconds", "存活秒数必须为正数")
	}
	if x.Status == "" {
		x.Status = KeyStatusPending
	}
	if !KeyValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func KeyValidStatus(s string) bool {
	switch s {
	case "pending", "completed", "expired":
		return true
	default:
		return false
	}
}

var keyTransitions = map[string]map[string]bool{
	KeyStatusPending:   {"completed": true, "expired": true},
	KeyStatusCompleted: {"expired": true},
	KeyStatusExpired:   {"pending": true},
}

func KeyCanTransition(from, to string) bool {
	if m, ok := keyTransitions[from]; ok {
		return m[to]
	}
	return false
}

type KeyFilter struct {
	Owner  string
	Status string
}

func (f KeyFilter) Match(x *Key) bool {
	if f.Owner != "" && x.Owner != f.Owner {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}

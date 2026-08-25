// CacheEntry 领域模型（缓存条目）。
package model

import (
	"strings"
	"time"
)

const (
	CacheEntryStatusFresh = "fresh"
	CacheEntryStatusStale = "stale"
)

type CacheEntry struct {
	ID         string    `json:"id"`
	Key        string    `json:"key"`
	Value      string    `json:"value"`
	TTLSeconds int       `json:"ttl_seconds"`
	ExpiresAt  int64     `json:"expires_at"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (x *CacheEntry) Validate() error {
	x.Key = strings.TrimSpace(x.Key)
	if x.Key == "" {
		return NewValidationError("key", "键不能为空")
	}
	x.Value = strings.TrimSpace(x.Value)
	if x.TTLSeconds <= 0 {
		return NewValidationError("ttl_seconds", "存活秒数必须为正数")
	}
	if x.ExpiresAt <= 0 {
		return NewValidationError("expires_at", "过期时间戳必须为正数")
	}
	if x.Status == "" {
		x.Status = CacheEntryStatusFresh
	}
	if !CacheEntryValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func CacheEntryValidStatus(s string) bool {
	switch s {
	case "fresh", "stale":
		return true
	default:
		return false
	}
}

var cache_entryTransitions = map[string]map[string]bool{
	CacheEntryStatusFresh: {"stale": true},
	CacheEntryStatusStale: {"fresh": true},
}

func CacheEntryCanTransition(from, to string) bool {
	if m, ok := cache_entryTransitions[from]; ok {
		return m[to]
	}
	return false
}

type CacheEntryFilter struct {
	Status string
}

func (f CacheEntryFilter) Match(x *CacheEntry) bool {
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}

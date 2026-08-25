// CleanupJob 领域模型（过期清理任务）。
package model

import (
	"strings"
	"time"
)

const (
	CleanupJobStatusIdle     = "idle"
	CleanupJobStatusRunning  = "running"
	CleanupJobStatusDone     = "done"
	CleanupJobTargetKeys     = "keys"
	CleanupJobTargetRequests = "requests"
	CleanupJobTargetCache    = "cache"
)

type CleanupJob struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Target    string    `json:"target"`
	BatchSize int       `json:"batch_size"`
	LastRunAt int64     `json:"last_run_at"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *CleanupJob) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "任务名不能为空")
	}
	x.Target = strings.TrimSpace(x.Target)
	if x.Target == "" {
		return NewValidationError("target", "清理目标不能为空")
	}
	if x.Target != "" {
		switch x.Target {
		case "keys", "requests", "cache":
		default:
			return NewValidationError("target", "清理目标不合法")
		}
	}
	if x.BatchSize <= 0 {
		return NewValidationError("batch_size", "批量大小必须为正数")
	}
	if x.LastRunAt <= 0 {
		return NewValidationError("last_run_at", "上次运行时间戳必须为正数")
	}
	if x.Status == "" {
		x.Status = CleanupJobStatusIdle
	}
	if !CleanupJobValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func CleanupJobValidStatus(s string) bool {
	switch s {
	case "idle", "running", "done":
		return true
	default:
		return false
	}
}

var cleanup_jobTransitions = map[string]map[string]bool{
	CleanupJobStatusIdle:    {"running": true},
	CleanupJobStatusRunning: {"done": true},
	CleanupJobStatusDone:    {"idle": true},
}

func CleanupJobCanTransition(from, to string) bool {
	if m, ok := cleanup_jobTransitions[from]; ok {
		return m[to]
	}
	return false
}

type CleanupJobFilter struct {
	Target string
	Status string
}

func (f CleanupJobFilter) Match(x *CleanupJob) bool {
	if f.Target != "" && x.Target != f.Target {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}

// Request 领域模型（请求记录）。
package model

import (
	"strings"
	"time"
)

type Request struct {
	ID           string    `json:"id"`
	KeyID        string    `json:"key_id"`
	Method       string    `json:"method"`
	Path         string    `json:"path"`
	PayloadHash  string    `json:"payload_hash"`
	ResponseCode int       `json:"response_code"`
	Timestamp    int64     `json:"timestamp"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (x *Request) Validate() error {
	x.KeyID = strings.TrimSpace(x.KeyID)
	if x.KeyID == "" {
		return NewValidationError("key_id", "键ID不能为空")
	}
	x.Method = strings.TrimSpace(x.Method)
	if x.Method == "" {
		return NewValidationError("method", "方法不能为空")
	}
	x.Path = strings.TrimSpace(x.Path)
	if x.Path == "" {
		return NewValidationError("path", "路径不能为空")
	}
	x.PayloadHash = strings.TrimSpace(x.PayloadHash)
	if x.Timestamp <= 0 {
		return NewValidationError("timestamp", "时间戳必须为正数")
	}
	return nil
}

type RequestFilter struct {
	KeyId  string
	Method string
}

func (f RequestFilter) Match(x *Request) bool {
	if f.KeyId != "" && x.KeyID != f.KeyId {
		return false
	}
	if f.Method != "" && x.Method != f.Method {
		return false
	}
	return true
}

// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"idempotencyservice/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateKey(x *model.Key) error
	GetKey(id string) (*model.Key, error)
	GetKeyByKey(v string) (*model.Key, error)
	ListKeys() []*model.Key
	UpdateKey(x *model.Key) error
	DeleteKey(id string) error
	CreateRequest(x *model.Request) error
	GetRequest(id string) (*model.Request, error)
	ListRequests() []*model.Request
	DeleteRequest(id string) error
	CreateDedupRule(x *model.DedupRule) error
	GetDedupRule(id string) (*model.DedupRule, error)
	GetDedupRuleByName(v string) (*model.DedupRule, error)
	ListDedupRules() []*model.DedupRule
	UpdateDedupRule(x *model.DedupRule) error
	DeleteDedupRule(id string) error
	CreateCacheEntry(x *model.CacheEntry) error
	GetCacheEntry(id string) (*model.CacheEntry, error)
	GetCacheEntryByKey(v string) (*model.CacheEntry, error)
	ListCacheEntrys() []*model.CacheEntry
	UpdateCacheEntry(x *model.CacheEntry) error
	DeleteCacheEntry(id string) error
	CreatePolicy(x *model.Policy) error
	GetPolicy(id string) (*model.Policy, error)
	GetPolicyByName(v string) (*model.Policy, error)
	ListPolicys() []*model.Policy
	UpdatePolicy(x *model.Policy) error
	DeletePolicy(id string) error
	CreateCleanupJob(x *model.CleanupJob) error
	GetCleanupJob(id string) (*model.CleanupJob, error)
	GetCleanupJobByName(v string) (*model.CleanupJob, error)
	ListCleanupJobs() []*model.CleanupJob
	UpdateCleanupJob(x *model.CleanupJob) error
	DeleteCleanupJob(id string) error
}

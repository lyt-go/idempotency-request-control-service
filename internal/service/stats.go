package service

import (
	"idempotencyservice/internal/model"
)

// Overview 返回全局统计总览：每个实体的总数与按状态分布。
func (s *Service) Overview() map[string]interface{} {
	return map[string]interface{}{
		"keys":          s.countByStatus("Key", s.store.ListKeys()),
		"requests":      s.countByStatus("Request", s.store.ListRequests()),
		"dedup-rules":   s.countByStatus("DedupRule", s.store.ListDedupRules()),
		"cache-entries": s.countByStatus("CacheEntry", s.store.ListCacheEntrys()),
		"policies":      s.countByStatus("Policy", s.store.ListPolicys()),
		"cleanup-jobs":  s.countByStatus("CleanupJob", s.store.ListCleanupJobs()),
	}
}

func (s *Service) countByStatus(kind string, list interface{}) map[string]interface{} {
	switch items := list.(type) {
	case []*model.Key:
		m := map[string]int{}
		for _, it := range items {
			m[it.Status]++
		}
		return map[string]interface{}{"total": len(items), "by_status": m}
	case []*model.Request:
		return map[string]interface{}{"total": len(items)}
	case []*model.DedupRule:
		m := map[string]int{}
		for _, it := range items {
			m[it.Status]++
		}
		return map[string]interface{}{"total": len(items), "by_status": m}
	case []*model.CacheEntry:
		m := map[string]int{}
		for _, it := range items {
			m[it.Status]++
		}
		return map[string]interface{}{"total": len(items), "by_status": m}
	case []*model.Policy:
		m := map[string]int{}
		for _, it := range items {
			m[it.Status]++
		}
		return map[string]interface{}{"total": len(items), "by_status": m}
	case []*model.CleanupJob:
		m := map[string]int{}
		for _, it := range items {
			m[it.Status]++
		}
		return map[string]interface{}{"total": len(items), "by_status": m}
	}
	return map[string]interface{}{"total": 0, "by_status": map[string]int{}}
}

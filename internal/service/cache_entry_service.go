package service

import (
	"sort"
	"time"

	"idempotencyservice/internal/model"
	"idempotencyservice/pkg/idgen"
)

func (s *Service) CreateCacheEntry(input model.CacheEntry) (*model.CacheEntry, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCacheEntryByKey(input.Key); err == nil {
		return nil, model.NewValidationError("key", "已存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateCacheEntry(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetCacheEntry(id string) (*model.CacheEntry, error) {
	return s.store.GetCacheEntry(id)
}

func (s *Service) ListCacheEntrys(filter model.CacheEntryFilter, page, size int) ([]*model.CacheEntry, int, error) {
	all := s.store.ListCacheEntrys()
	matched := make([]*model.CacheEntry, 0, len(all))
	for _, x := range all {
		if filter.Match(x) {
			matched = append(matched, x)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.CacheEntry{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCacheEntry(id string, input model.CacheEntry) (*model.CacheEntry, error) {
	exist, err := s.store.GetCacheEntry(id)
	if err != nil {
		return nil, err
	}
	exist.Key = input.Key
	exist.Value = input.Value
	exist.TTLSeconds = input.TTLSeconds
	exist.ExpiresAt = input.ExpiresAt
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateCacheEntry(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteCacheEntry(id string) error {
	return s.store.DeleteCacheEntry(id)
}

func (s *Service) TransitionCacheEntry(id, target string) (*model.CacheEntry, error) {
	if !model.CacheEntryValidStatus(target) {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	exist, err := s.store.GetCacheEntry(id)
	if err != nil {
		return nil, err
	}
	if !model.CacheEntryCanTransition(exist.Status, target) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+target)
	}
	exist.Status = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateCacheEntry(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

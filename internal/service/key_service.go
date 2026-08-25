package service

import (
	"sort"
	"time"

	"idempotencyservice/internal/model"
	"idempotencyservice/pkg/idgen"
)

func (s *Service) CreateKey(input model.Key) (*model.Key, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetKeyByKey(input.Key); err == nil {
		return nil, model.NewValidationError("key", "已存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateKey(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetKey(id string) (*model.Key, error) {
	return s.store.GetKey(id)
}

func (s *Service) ListKeys(filter model.KeyFilter, page, size int) ([]*model.Key, int, error) {
	all := s.store.ListKeys()
	matched := make([]*model.Key, 0, len(all))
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
		return []*model.Key{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateKey(id string, input model.Key) (*model.Key, error) {
	exist, err := s.store.GetKey(id)
	if err != nil {
		return nil, err
	}
	exist.Key = input.Key
	exist.Owner = input.Owner
	exist.Scope = input.Scope
	exist.TTLSeconds = input.TTLSeconds
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateKey(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteKey(id string) error {
	return s.store.DeleteKey(id)
}

func (s *Service) TransitionKey(id, target string) (*model.Key, error) {
	if !model.KeyValidStatus(target) {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	exist, err := s.store.GetKey(id)
	if err != nil {
		return nil, err
	}
	if !model.KeyCanTransition(exist.Status, target) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+target)
	}
	exist.Status = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateKey(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

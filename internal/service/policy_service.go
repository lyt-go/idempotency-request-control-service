package service

import (
	"sort"
	"time"

	"idempotencyservice/internal/model"
	"idempotencyservice/pkg/idgen"
)

func (s *Service) CreatePolicy(input model.Policy) (*model.Policy, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetPolicyByName(input.Name); err == nil {
		return nil, model.NewValidationError("name", "已存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreatePolicy(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetPolicy(id string) (*model.Policy, error) {
	return s.store.GetPolicy(id)
}

func (s *Service) ListPolicys(filter model.PolicyFilter, page, size int) ([]*model.Policy, int, error) {
	all := s.store.ListPolicys()
	matched := make([]*model.Policy, 0, len(all))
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
		return []*model.Policy{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdatePolicy(id string, input model.Policy) (*model.Policy, error) {
	exist, err := s.store.GetPolicy(id)
	if err != nil {
		return nil, err
	}
	exist.Name = input.Name
	exist.Scope = input.Scope
	exist.Action = input.Action
	exist.Priority = input.Priority
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdatePolicy(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeletePolicy(id string) error {
	return s.store.DeletePolicy(id)
}

func (s *Service) TransitionPolicy(id, target string) (*model.Policy, error) {
	if !model.PolicyValidStatus(target) {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	exist, err := s.store.GetPolicy(id)
	if err != nil {
		return nil, err
	}
	if !model.PolicyCanTransition(exist.Status, target) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+target)
	}
	exist.Status = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdatePolicy(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

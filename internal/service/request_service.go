package service

import (
	"sort"
	"time"

	"idempotencyservice/internal/model"
	"idempotencyservice/pkg/idgen"
)

func (s *Service) CreateRequest(input model.Request) (*model.Request, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateRequest(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetRequest(id string) (*model.Request, error) {
	return s.store.GetRequest(id)
}

func (s *Service) ListRequests(filter model.RequestFilter, page, size int) ([]*model.Request, int, error) {
	all := s.store.ListRequests()
	matched := make([]*model.Request, 0, len(all))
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
		return []*model.Request{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteRequest(id string) error {
	return s.store.DeleteRequest(id)
}

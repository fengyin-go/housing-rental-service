package service

import (
	"sort"
	"time"

	"rental/internal/model"
	"rental/internal/store"
	"rental/pkg/idgen"
)

// CreateTenant 创建租客。
func (s *Service) CreateTenant(t model.Tenant) (*model.Tenant, error) {
	if err := t.Validate(); err != nil {
		return nil, err
	}
	t.ID = idgen.Hex()
	t.CreatedAt = time.Now()
	if err := s.store.CreateTenantUnique(&t); err != nil {
		if err == store.ErrConflict {
			return nil, model.NewValidationError("phone", "联系电话已存在")
		}
		return nil, err
	}
	return &t, nil
}

func (s *Service) GetTenant(id string) (*model.Tenant, error) {
	return s.store.GetTenant(id)
}

func (s *Service) ListTenants(filter model.TenantFilter, page, size int) ([]*model.Tenant, int, error) {
	all := s.store.ListTenants()
	matched := make([]*model.Tenant, 0, len(all))
	for _, t := range all {
		if filter.Match(t) {
			matched = append(matched, t)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Tenant{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateTenant 更新租客信息。
func (s *Service) UpdateTenant(id string, in model.Tenant) (*model.Tenant, error) {
	t, err := s.store.GetTenant(id)
	if err != nil {
		return nil, err
	}
	t.Name = in.Name
	t.Phone = in.Phone
	t.IDCard = in.IDCard
	if err := t.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateTenant(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) DeleteTenant(id string) error {
	return s.store.DeleteTenant(id)
}

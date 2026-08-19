package service

import (
	"sort"
	"time"

	"rental/internal/model"
	"rental/pkg/idgen"
)

// CreateProperty 创建房源。
func (s *Service) CreateProperty(p model.Property) (*model.Property, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	p.ID = idgen.Hex()
	now := time.Now()
	p.CreatedAt = now
	p.UpdatedAt = now
	if err := s.store.CreateProperty(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Service) GetProperty(id string) (*model.Property, error) {
	return s.store.GetProperty(id)
}

func (s *Service) ListProperties(filter model.PropertyFilter, page, size int) ([]*model.Property, int, error) {
	all := s.store.ListProperties()
	matched := make([]*model.Property, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Property{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateProperty 更新房源可编辑字段。
func (s *Service) UpdateProperty(id string, in model.Property) (*model.Property, error) {
	p, err := s.store.GetProperty(id)
	if err != nil {
		return nil, err
	}
	p.Title = in.Title
	p.Address = in.Address
	p.Area = in.Area
	p.MonthlyRent = in.MonthlyRent
	p.Status = in.Status
	if err := p.Validate(); err != nil {
		return nil, err
	}
	p.UpdatedAt = time.Now()
	if err := s.store.UpdateProperty(p); err != nil {
		return nil, err
	}
	return p, nil
}

// ChangePropertyStatus 变更房源状态（vacant/rented/offline）。
func (s *Service) ChangePropertyStatus(id, status string) (*model.Property, error) {
	p, err := s.store.GetProperty(id)
	if err != nil {
		return nil, err
	}
	switch status {
	case model.PropertyVacant, model.PropertyRented, model.PropertyOffline:
		p.Status = status
	default:
		return nil, model.NewValidationError("status", "房源状态不合法")
	}
	p.UpdatedAt = time.Now()
	if err := s.store.UpdateProperty(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) DeleteProperty(id string) error {
	return s.store.DeleteProperty(id)
}

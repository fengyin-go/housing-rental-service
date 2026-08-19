package service

import (
	"sort"
	"time"

	"rental/internal/model"
	"rental/internal/store"
	"rental/pkg/idgen"
)

// CreateRepair 创建报修单。
func (s *Service) CreateRepair(in model.Repair) (*model.Repair, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	// 跨实体校验：房源与租客必须存在
	if _, err := s.store.GetProperty(in.PropertyID); err != nil {
		return nil, err
	}
	if _, err := s.store.GetTenant(in.TenantID); err != nil {
		return nil, err
	}
	in.ID = idgen.Hex()
	in.Status = model.RepairPending
	now := time.Now()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateRepair(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetRepair(id string) (*model.Repair, error) {
	return s.store.GetRepair(id)
}

func (s *Service) ListRepairs(filter model.RepairFilter, page, size int) ([]*model.Repair, int, error) {
	all := s.store.ListRepairs()
	matched := make([]*model.Repair, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Repair{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// TransitionRepair 报修状态流转。
func (s *Service) TransitionRepair(id, status string) (*model.Repair, error) {
	r, err := s.store.GetRepair(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionRepair(r.Status, status) {
		return nil, model.NewValidationError("status", "报修状态不可从当前状态流转")
	}
	next := *r
	next.Status = status
	next.UpdatedAt = time.Now()
	if err := s.store.TransitionRepairOnce(&next); err != nil {
		if err == store.ErrConflict {
			return nil, model.NewValidationError("status", "报修状态已被其他请求更新")
		}
		return nil, err
	}
	return &next, nil
}

func (s *Service) DeleteRepair(id string) error {
	return s.store.DeleteRepair(id)
}

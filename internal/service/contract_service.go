package service

import (
	"sort"
	"time"

	"rental/internal/model"
	"rental/pkg/idgen"
)

// CreateContract 创建租赁合同（草稿状态）。
func (s *Service) CreateContract(in model.Contract) (*model.Contract, error) {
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
	in.Status = model.ContractDraft
	now := time.Now()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateContract(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetContract(id string) (*model.Contract, error) {
	return s.store.GetContract(id)
}

func (s *Service) ListContracts(filter model.ContractFilter, page, size int) ([]*model.Contract, int, error) {
	all := s.store.ListContracts()
	matched := make([]*model.Contract, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Contract{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// ActivateContract 激活合同：草稿 → 生效，并占用房源。
func (s *Service) ActivateContract(id string) (*model.Contract, error) {
	c, err := s.store.GetContract(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionContract(c.Status, model.ContractActive) {
		return nil, model.NewValidationError("status", "当前状态不可激活")
	}
	property, err := s.store.GetProperty(c.PropertyID)
	if err != nil {
		return nil, err
	}
	if property.Status != model.PropertyVacant {
		return nil, model.NewValidationError("property_id", "房源当前不可出租")
	}
	c.Status = model.ContractActive
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateContract(c); err != nil {
		return nil, err
	}
	// 占用房源
	property.Status = model.PropertyRented
	property.UpdatedAt = time.Now()
	if err := s.store.UpdateProperty(property); err != nil {
		return nil, err
	}
	return c, nil
}

// TerminateContract 终止合同：生效 → 终止，并释放房源。
func (s *Service) TerminateContract(id string) (*model.Contract, error) {
	c, err := s.store.GetContract(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionContract(c.Status, model.ContractTerminated) {
		return nil, model.NewValidationError("status", "当前状态不可终止")
	}
	c.Status = model.ContractTerminated
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateContract(c); err != nil {
		return nil, err
	}
	if err := s.releaseProperty(c.PropertyID); err != nil {
		return nil, err
	}
	return c, nil
}

// ExpireContract 到期合同：生效 → 到期，并释放房源。
func (s *Service) ExpireContract(id string) (*model.Contract, error) {
	c, err := s.store.GetContract(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionContract(c.Status, model.ContractExpired) {
		return nil, model.NewValidationError("status", "当前状态不可标记到期")
	}
	c.Status = model.ContractExpired
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateContract(c); err != nil {
		return nil, err
	}
	if err := s.releaseProperty(c.PropertyID); err != nil {
		return nil, err
	}
	return c, nil
}

// releaseProperty 将房源释放为空置。
func (s *Service) releaseProperty(propertyID string) error {
	property, err := s.store.GetProperty(propertyID)
	if err != nil {
		return err
	}
	if property.Status == model.PropertyRented {
		property.Status = model.PropertyVacant
		property.UpdatedAt = time.Now()
		if err := s.store.UpdateProperty(property); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) DeleteContract(id string) error {
	return s.store.DeleteContract(id)
}

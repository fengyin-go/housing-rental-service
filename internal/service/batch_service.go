package service

import (
	"errors"
	"time"

	"rental/internal/model"
	"rental/internal/store"
)

// BatchTenantResult 批量创建租客的单条结果。
type BatchTenantResult struct {
	Name    string `json:"name"`
	Success bool   `json:"success"`
	ID      string `json:"id,omitempty"`
	Error   string `json:"error,omitempty"`
}

// BatchCreateTenants 批量创建租客，返回逐条结果（部分成功不阻断）。
func (s *Service) BatchCreateTenants(inputs []model.Tenant) ([]*BatchTenantResult, error) {
	results := make([]*BatchTenantResult, 0, len(inputs))
	for _, in := range inputs {
		res := &BatchTenantResult{Name: in.Name}
		tenant, err := s.CreateTenant(in)
		if err != nil {
			res.Error = err.Error()
		} else {
			res.Success = true
			res.ID = tenant.ID
		}
		results = append(results, res)
	}
	return results, nil
}

// BatchMarkOverdue 将某合同下所有未缴账单原子地标记为逾期，返回处理数量。
// 每张账单走 compare-and-update：若已被并发缴费等流转则跳过，绝不覆盖终态。
func (s *Service) BatchMarkOverdue(contractID string) (int, error) {
	if _, err := s.store.GetContract(contractID); err != nil {
		return 0, err
	}
	bills := s.store.ListBills()
	count := 0
	for _, b := range bills {
		if b.ContractID != contractID || b.Status != model.BillUnpaid {
			continue
		}
		_, err := s.store.UpdateBillIfStatus(b.ID, model.BillUnpaid, func(b *model.Bill) {
			b.Status = model.BillOverdue
			b.PaidAt = nil
		})
		if err != nil {
			if errors.Is(err, store.ErrConflict) {
				// 账单已被并发流转（如缴费），跳过以避免覆盖终态。
				continue
			}
			return count, err
		}
		count++
	}
	return count, nil
}

// ExportSnapshot 全量数据导出快照。
type ExportSnapshot struct {
	Properties []*model.Property `json:"properties"`
	Tenants    []*model.Tenant    `json:"tenants"`
	Contracts  []*model.Contract  `json:"contracts"`
	Bills      []*model.Bill      `json:"bills"`
	Repairs    []*model.Repair    `json:"repairs"`
	Payments   []*model.Payment   `json:"payments"`
	ExportedAt time.Time          `json:"exported_at"`
}

// Export 导出当前内存中的全量数据。
func (s *Service) Export() (*ExportSnapshot, error) {
	return &ExportSnapshot{
		Properties: s.store.ListProperties(),
		Tenants:    s.store.ListTenants(),
		Contracts:  s.store.ListContracts(),
		Bills:      s.store.ListBills(),
		Repairs:    s.store.ListRepairs(),
		Payments:   s.store.ListPayments(),
		ExportedAt: time.Now(),
	}, nil
}

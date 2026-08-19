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

// BatchMarkOverdue 将某合同下所有未缴账单标记为逾期，返回实际流转的数量。
// 逐条原子流转，并发催收任务重叠处理同一账单时只会被先完成的一方计入，
// 避免重复流转与重复通知。
func (s *Service) BatchMarkOverdue(contractID string) (int, error) {
	if _, err := s.store.GetContract(contractID); err != nil {
		return 0, err
	}
	count := 0
	for _, b := range s.store.ListBills() {
		// 仅按不可变字段（ContractID）过滤；状态由 TransitionBillStatus 在写锁内原子判定，
		// 不读快照里的可变 Status，避免与并发流转的数据竞争。
		if b.ContractID != contractID {
			continue
		}
		if _, err := s.store.TransitionBillStatus(b.ID, model.BillUnpaid, model.BillOverdue); err != nil {
			if errors.Is(err, store.ErrConflict) {
				continue // 非未缴（已被并发任务逾期或已缴费），跳过不重复计入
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
	Tenants    []*model.Tenant   `json:"tenants"`
	Contracts  []*model.Contract `json:"contracts"`
	Bills      []*model.Bill     `json:"bills"`
	Repairs    []*model.Repair   `json:"repairs"`
	Payments   []*model.Payment  `json:"payments"`
	ExportedAt time.Time         `json:"exported_at"`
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

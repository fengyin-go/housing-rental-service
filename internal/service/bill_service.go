package service

import (
	"errors"
	"sort"
	"time"

	"rental/internal/model"
	"rental/internal/store"
	"rental/pkg/idgen"
)

// GenerateBill 为生效合同生成某账期账单。
func (s *Service) GenerateBill(contractID, period string) (*model.Bill, error) {
	contract, err := s.store.GetContract(contractID)
	if err != nil {
		return nil, err
	}
	if contract.Status != model.ContractActive {
		return nil, model.NewValidationError("contract_id", "仅生效中的合同可生成账单")
	}
	if _, err := s.store.GetBillByContractPeriod(contractID, period); err == nil {
		return nil, model.NewValidationError("period", "该账期账单已存在")
	}
	bill := &model.Bill{
		ID:         idgen.Hex(),
		ContractID: contractID,
		TenantID:   contract.TenantID,
		Period:     period,
		Amount:     contract.MonthlyRent,
		Status:     model.BillUnpaid,
		CreatedAt:  time.Now(),
	}
	if err := bill.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateBill(bill); err != nil {
		return nil, err
	}
	return bill, nil
}

func (s *Service) GetBill(id string) (*model.Bill, error) {
	return s.store.GetBill(id)
}

func (s *Service) ListBills(filter model.BillFilter, page, size int) ([]*model.Bill, int, error) {
	all := s.store.ListBills()
	matched := make([]*model.Bill, 0, len(all))
	for _, b := range all {
		if filter.Match(b) {
			matched = append(matched, b)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].Period != matched[j].Period {
			return matched[i].Period > matched[j].Period
		}
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Bill{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// PayBill 缴费：原子地将账单由未缴流转为已缴，并生成缴费记录。
// 状态流转在存储层以 compare-and-update 原子完成，确保与并发的逾期标记互斥——
// 只有一方能赢得未缴账单，避免出现账单已逾期却挂着缴费流水、或账单已缴却被覆盖回逾期的不一致。
func (s *Service) PayBill(id, method string) (*model.Bill, error) {
	b, err := s.store.GetBill(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionBill(b.Status, model.BillPaid) {
		return nil, model.NewValidationError("status", "当前状态不可标记已缴")
	}
	now := time.Now()
	updated, err := s.store.UpdateBillIfStatus(id, model.BillUnpaid, func(b *model.Bill) {
		b.Status = model.BillPaid
		b.PaidAt = &now
	})
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			// 并发竞争失败：账单已被另一方流转（如逾期标记），按状态不可流转处理。
			return nil, model.NewValidationError("status", "当前状态不可标记已缴")
		}
		return nil, err
	}
	payment := &model.Payment{
		ID:         idgen.Hex(),
		BillID:     updated.ID,
		ContractID: updated.ContractID,
		TenantID:   updated.TenantID,
		Amount:     updated.Amount,
		Method:     method,
		PaidAt:     now,
	}
	if err := payment.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreatePayment(payment); err != nil {
		return nil, err
	}
	return updated, nil
}

// MarkBillOverdue 标记账单逾期：原子地将账单由未缴流转为逾期。
// 与缴费并发时，存储层 compare-and-update 保证只有一方胜出。
func (s *Service) MarkBillOverdue(id string) (*model.Bill, error) {
	b, err := s.store.GetBill(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionBill(b.Status, model.BillOverdue) {
		return nil, model.NewValidationError("status", "当前状态不可标记逾期")
	}
	updated, err := s.store.UpdateBillIfStatus(id, model.BillUnpaid, func(b *model.Bill) {
		b.Status = model.BillOverdue
	})
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			// 并发竞争失败：账单已被另一方流转（如缴费），按状态不可流转处理。
			return nil, model.NewValidationError("status", "当前状态不可标记逾期")
		}
		return nil, err
	}
	return updated, nil
}

func (s *Service) DeleteBill(id string) error {
	return s.store.DeleteBill(id)
}

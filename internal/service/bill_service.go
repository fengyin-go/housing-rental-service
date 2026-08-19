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

// PayBill 缴费：标记账单已缴并生成缴费记录。
func (s *Service) PayBill(id, method string) (*model.Bill, error) {
	b, err := s.store.GetBill(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionBill(b.Status, model.BillPaid) {
		return nil, model.NewValidationError("status", "当前状态不可标记已缴")
	}
	now := time.Now()
	b.Status = model.BillPaid
	b.PaidAt = &now
	if err := s.store.UpdateBill(b); err != nil {
		return nil, err
	}
	payment := &model.Payment{
		ID:         idgen.Hex(),
		BillID:     b.ID,
		ContractID: b.ContractID,
		TenantID:   b.TenantID,
		Amount:     b.Amount,
		Method:     method,
		PaidAt:     now,
	}
	if err := payment.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreatePayment(payment); err != nil {
		return nil, err
	}
	return b, nil
}

// MarkBillOverdue 标记账单逾期。
// 通过原子状态流转（unpaid→overdue）保证并发催收任务重叠时只有一个能真正完成流转，
// 重复调用（账单已逾期）返回校验错误而非成功，避免被当成成功并重复发送通知。
func (s *Service) MarkBillOverdue(id string) (*model.Bill, error) {
	b, err := s.store.TransitionBillStatus(id, model.BillUnpaid, model.BillOverdue)
	if err == nil {
		return b, nil
	}
	if !errors.Is(err, store.ErrConflict) {
		return nil, err // ErrNotFound 等
	}
	// 状态不匹配：区分「已逾期（重复流转）」与「不可流转（如已缴费）」
	cur, gerr := s.store.GetBill(id)
	if gerr != nil {
		return nil, gerr
	}
	if cur.Status == model.BillOverdue {
		return nil, model.NewValidationError("status", "账单已标记逾期")
	}
	return nil, model.NewValidationError("status", "当前状态不可标记逾期")
}

func (s *Service) DeleteBill(id string) error {
	return s.store.DeleteBill(id)
}

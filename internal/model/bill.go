package model

import (
	"regexp"
	"strings"
	"time"
)

// 账单状态。
const (
	BillUnpaid  = "unpaid"  // 未缴
	BillPaid    = "paid"    // 已缴
	BillOverdue = "overdue" // 逾期
)

// billTransitions 账单状态机。
var billTransitions = map[string]map[string]bool{
	BillUnpaid:  {BillPaid: true, BillOverdue: true},
	BillOverdue: {BillPaid: true},
}

// CanTransitionBill 判断账单状态是否可流转。
func CanTransitionBill(from, to string) bool {
	if m, ok := billTransitions[from]; ok {
		return m[to]
	}
	return false
}

func CanMarkBillOverdue(b *Bill) bool {
	return b != nil && b.Status == BillUnpaid && b.PaidAt == nil
}

var periodRe = regexp.MustCompile(`^\d{4}-\d{2}$`)

// Bill 租金账单。金额单位「分」。
type Bill struct {
	ID         string     `json:"id"`
	ContractID string     `json:"contract_id"`
	TenantID   string     `json:"tenant_id"`
	Period     string     `json:"period"` // 账期 YYYY-MM
	Amount     int64      `json:"amount"`
	Status     string     `json:"status"`
	PaidAt     *time.Time `json:"paid_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (b *Bill) Validate() error {
	b.ContractID = strings.TrimSpace(b.ContractID)
	b.TenantID = strings.TrimSpace(b.TenantID)
	b.Period = strings.TrimSpace(b.Period)
	if b.ContractID == "" {
		return NewValidationError("contract_id", "合同 ID 不能为空")
	}
	if b.TenantID == "" {
		return NewValidationError("tenant_id", "租客 ID 不能为空")
	}
	if !periodRe.MatchString(b.Period) {
		return NewValidationError("period", "账期格式必须为 YYYY-MM")
	}
	if b.Amount <= 0 {
		return NewValidationError("amount", "账单金额必须大于 0")
	}
	if b.Status == "" {
		b.Status = BillUnpaid
	}
	if !validBillStatus(b.Status) {
		return NewValidationError("status", "账单状态不合法")
	}
	return nil
}

func (b *Bill) UniqueKey() string {
	return b.ContractID + ":" + b.Period
}

func validBillStatus(s string) bool {
	return s == BillUnpaid || s == BillPaid || s == BillOverdue
}

// BillFilter 账单筛选条件。
type BillFilter struct {
	Status     string
	TenantID   string
	ContractID string
	Period     string
}

func (f BillFilter) Match(b *Bill) bool {
	if f.Status != "" && b.Status != f.Status {
		return false
	}
	if f.TenantID != "" && b.TenantID != f.TenantID {
		return false
	}
	if f.ContractID != "" && b.ContractID != f.ContractID {
		return false
	}
	if f.Period != "" && b.Period != f.Period {
		return false
	}
	return true
}

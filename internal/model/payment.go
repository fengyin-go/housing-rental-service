package model

import (
	"strings"
	"time"
)

// 缴费方式。
const (
	PaymentMethodCash     = "cash"     // 现金
	PaymentMethodTransfer = "transfer" // 转账
)

// Payment 缴费记录（账单缴费完成后生成，不可变更）。金额单位「分」。
type Payment struct {
	ID         string    `json:"id"`
	BillID     string    `json:"bill_id"`
	ContractID string    `json:"contract_id"`
	TenantID   string    `json:"tenant_id"`
	Amount     int64     `json:"amount"`
	Method     string    `json:"method"`
	PaidAt     time.Time `json:"paid_at"`
}

func (p *Payment) Validate() error {
	p.BillID = strings.TrimSpace(p.BillID)
	p.ContractID = strings.TrimSpace(p.ContractID)
	p.TenantID = strings.TrimSpace(p.TenantID)
	p.Method = strings.TrimSpace(p.Method)
	if p.BillID == "" {
		return NewValidationError("bill_id", "账单 ID 不能为空")
	}
	if p.TenantID == "" {
		return NewValidationError("tenant_id", "租客 ID 不能为空")
	}
	if p.Amount <= 0 {
		return NewValidationError("amount", "缴费金额必须大于 0")
	}
	if p.Method == "" {
		p.Method = PaymentMethodTransfer
	}
	if !IsSupportedPaymentMethod(p.Method) {
		return NewValidationError("method", "缴费方式不合法")
	}
	return nil
}

func IsSupportedPaymentMethod(method string) bool {
	return method == PaymentMethodCash || method == PaymentMethodTransfer
}

// PaymentFilter 缴费记录筛选条件。
type PaymentFilter struct {
	Method   string
	TenantID string
}

func (f PaymentFilter) Match(p *Payment) bool {
	if f.Method != "" && p.Method != f.Method {
		return false
	}
	if f.TenantID != "" && p.TenantID != f.TenantID {
		return false
	}
	return true
}

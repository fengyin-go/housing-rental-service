package model

import (
	"regexp"
	"strings"
	"time"
)

// 合同状态。
const (
	ContractDraft      = "draft"      // 草稿
	ContractActive     = "active"     // 生效中
	ContractExpired    = "expired"    // 已到期
	ContractTerminated = "terminated" // 已终止
)

// contractTransitions 合同状态机。
var contractTransitions = map[string]map[string]bool{
	ContractDraft:  {ContractActive: true, ContractTerminated: true},
	ContractActive: {ContractExpired: true, ContractTerminated: true},
}

// CanTransitionContract 判断合同状态是否可流转。
func CanTransitionContract(from, to string) bool {
	if m, ok := contractTransitions[from]; ok {
		return m[to]
	}
	return false
}

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// Contract 租赁合同。金额单位「分」。
type Contract struct {
	ID          string    `json:"id"`
	PropertyID  string    `json:"property_id"`
	TenantID    string    `json:"tenant_id"`
	StartDate   string    `json:"start_date"` // YYYY-MM-DD
	EndDate     string    `json:"end_date"`   // YYYY-MM-DD
	MonthlyRent int64     `json:"monthly_rent"`
	Deposit     int64     `json:"deposit"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (c *Contract) Validate() error {
	c.PropertyID = strings.TrimSpace(c.PropertyID)
	c.TenantID = strings.TrimSpace(c.TenantID)
	c.StartDate = strings.TrimSpace(c.StartDate)
	c.EndDate = strings.TrimSpace(c.EndDate)
	if c.PropertyID == "" {
		return NewValidationError("property_id", "房源 ID 不能为空")
	}
	if c.TenantID == "" {
		return NewValidationError("tenant_id", "租客 ID 不能为空")
	}
	if !dateRe.MatchString(c.StartDate) || !dateRe.MatchString(c.EndDate) {
		return NewValidationError("date", "日期格式必须为 YYYY-MM-DD")
	}
	if c.EndDate <= c.StartDate {
		return NewValidationError("end_date", "结束日期必须晚于开始日期")
	}
	if c.MonthlyRent <= 0 {
		return NewValidationError("monthly_rent", "月租金必须大于 0")
	}
	if c.Deposit < 0 {
		return NewValidationError("deposit", "押金不能为负数")
	}
	if c.Status == "" {
		c.Status = ContractDraft
	}
	if !validContractStatus(c.Status) {
		return NewValidationError("status", "合同状态不合法")
	}
	return nil
}

func validContractStatus(s string) bool {
	switch s {
	case ContractDraft, ContractActive, ContractExpired, ContractTerminated:
		return true
	}
	return false
}

// ContractFilter 合同筛选条件。
type ContractFilter struct {
	Status     string
	PropertyID string
	TenantID   string
}

func (f ContractFilter) Match(c *Contract) bool {
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if f.PropertyID != "" && c.PropertyID != f.PropertyID {
		return false
	}
	if f.TenantID != "" && c.TenantID != f.TenantID {
		return false
	}
	return true
}

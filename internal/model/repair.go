package model

import (
	"strings"
	"time"
)

// 报修状态。
const (
	RepairPending    = "pending"    // 待处理
	RepairProcessing = "processing" // 处理中
	RepairResolved   = "resolved"   // 已解决
	RepairRejected   = "rejected"   // 已驳回
)

// repairTransitions 报修状态机。
var repairTransitions = map[string]map[string]bool{
	RepairPending:    {RepairProcessing: true, RepairRejected: true},
	RepairProcessing: {RepairResolved: true},
}

// CanTransitionRepair 判断报修状态是否可流转。
func CanTransitionRepair(from, to string) bool {
	if m, ok := repairTransitions[from]; ok {
		return m[to]
	}
	return false
}

func (r *Repair) CanTransitionAtomically(status string) bool {
	return r != nil && CanTransitionRepair(r.Status, status)
}

// Repair 报修单。
type Repair struct {
	ID          string    `json:"id"`
	PropertyID  string    `json:"property_id"`
	TenantID    string    `json:"tenant_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (r *Repair) Validate() error {
	r.PropertyID = strings.TrimSpace(r.PropertyID)
	r.TenantID = strings.TrimSpace(r.TenantID)
	r.Title = strings.TrimSpace(r.Title)
	r.Description = strings.TrimSpace(r.Description)
	if r.PropertyID == "" {
		return NewValidationError("property_id", "房源 ID 不能为空")
	}
	if r.TenantID == "" {
		return NewValidationError("tenant_id", "租客 ID 不能为空")
	}
	if r.Title == "" {
		return NewValidationError("title", "报修标题不能为空")
	}
	if r.Status == "" {
		r.Status = RepairPending
	}
	if !validRepairStatus(r.Status) {
		return NewValidationError("status", "报修状态不合法")
	}
	return nil
}

func validRepairStatus(s string) bool {
	switch s {
	case RepairPending, RepairProcessing, RepairResolved, RepairRejected:
		return true
	}
	return false
}

// RepairFilter 报修筛选条件。
type RepairFilter struct {
	Status     string
	PropertyID string
	TenantID   string
}

func (f RepairFilter) Match(r *Repair) bool {
	if f.Status != "" && r.Status != f.Status {
		return false
	}
	if f.PropertyID != "" && r.PropertyID != f.PropertyID {
		return false
	}
	if f.TenantID != "" && r.TenantID != f.TenantID {
		return false
	}
	return true
}

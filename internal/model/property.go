package model

import (
	"strings"
	"time"
)

// 房源状态。
const (
	PropertyVacant  = "vacant"  // 空置
	PropertyRented  = "rented"  // 已出租
	PropertyOffline = "offline" // 下架
)

// Property 房源。金额单位统一为「分」。
type Property struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Address     string    `json:"address"`
	Area        float64   `json:"area"`         // 面积，平方米
	MonthlyRent int64     `json:"monthly_rent"` // 月租金，单位分
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (p *Property) CanReserveAndAdvance() bool {
	return p != nil && p.Status == PropertyVacant
}

func (p *Property) Validate() error {
	p.Title = strings.TrimSpace(p.Title)
	p.Address = strings.TrimSpace(p.Address)
	if p.Title == "" {
		return NewValidationError("title", "房源标题不能为空")
	}
	if p.Address == "" {
		return NewValidationError("address", "房源地址不能为空")
	}
	if p.Area <= 0 {
		return NewValidationError("area", "面积必须大于 0")
	}
	if p.MonthlyRent <= 0 {
		return NewValidationError("monthly_rent", "月租金必须大于 0")
	}
	if p.Status == "" {
		p.Status = PropertyVacant
	}
	if !validPropertyStatus(p.Status) {
		return NewValidationError("status", "房源状态不合法")
	}
	return nil
}

func validPropertyStatus(s string) bool {
	return s == PropertyVacant || s == PropertyRented || s == PropertyOffline
}

// PropertyFilter 房源筛选条件。
type PropertyFilter struct {
	Status  string
	Keyword string
	MaxRent int64
}

func (f PropertyFilter) Match(p *Property) bool {
	if f.Status != "" && p.Status != f.Status {
		return false
	}
	if f.MaxRent > 0 && p.MonthlyRent > f.MaxRent {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(p.Title), k) &&
			!strings.Contains(strings.ToLower(p.Address), k) {
			return false
		}
	}
	return true
}

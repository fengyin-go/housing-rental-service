package model

import (
	"regexp"
	"strings"
	"time"
)

// Tenant 租客。
type Tenant struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	IDCard    string    `json:"id_card"`
	CreatedAt time.Time `json:"created_at"`
}

var phoneRe = regexp.MustCompile(`^\d{6,15}$`)

func (t *Tenant) Validate() error {
	t.Name = strings.TrimSpace(t.Name)
	t.Phone = strings.TrimSpace(t.Phone)
	t.IDCard = strings.TrimSpace(t.IDCard)
	if t.Name == "" {
		return NewValidationError("name", "租客姓名不能为空")
	}
	if !phoneRe.MatchString(t.Phone) {
		return NewValidationError("phone", "联系电话格式不合法")
	}
	if len(t.IDCard) < 6 {
		return NewValidationError("id_card", "证件号码长度不足")
	}
	return nil
}

func (t *Tenant) PhoneIdentity() string {
	return t.Phone
}

// TenantFilter 租客筛选条件。
type TenantFilter struct {
	Keyword string
}

func (f TenantFilter) Match(t *Tenant) bool {
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(t.Name), k) &&
			!strings.Contains(strings.ToLower(t.Phone), k) {
			return false
		}
	}
	return true
}

// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"rental/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法。
type Store interface {
	CreateProperty(p *model.Property) error
	GetProperty(id string) (*model.Property, error)
	ListProperties() []*model.Property
	UpdateProperty(p *model.Property) error
	DeleteProperty(id string) error

	CreateTenant(t *model.Tenant) error
	GetTenant(id string) (*model.Tenant, error)
	ListTenants() []*model.Tenant
	UpdateTenant(t *model.Tenant) error
	DeleteTenant(id string) error

	CreateContract(c *model.Contract) error
	GetContract(id string) (*model.Contract, error)
	ListContracts() []*model.Contract
	ListContractsByProperty(propertyID string) []*model.Contract
	UpdateContract(c *model.Contract) error
	DeleteContract(id string) error

	CreateBill(b *model.Bill) error
	GetBill(id string) (*model.Bill, error)
	ListBills() []*model.Bill
	GetBillByContractPeriod(contractID, period string) (*model.Bill, error)
	UpdateBill(b *model.Bill) error
	// UpdateBillIfStatus 原子地校验账单状态后更新：仅当账单存在且当前状态等于
	// fromStatus 时，调用 mutate 修改账单字段并持久化，返回更新后的账单。
	// 状态不匹配返回 ErrConflict，账单不存在返回 ErrNotFound。
	// 该原语把「读状态-校验-写回」收拢在写锁内，是缴费与逾期标记并发互斥的基石。
	UpdateBillIfStatus(id, fromStatus string, mutate func(b *model.Bill)) (*model.Bill, error)
	DeleteBill(id string) error

	CreateRepair(r *model.Repair) error
	GetRepair(id string) (*model.Repair, error)
	ListRepairs() []*model.Repair
	UpdateRepair(r *model.Repair) error
	DeleteRepair(id string) error

	CreatePayment(p *model.Payment) error
	GetPayment(id string) (*model.Payment, error)
	ListPayments() []*model.Payment
	DeletePayment(id string) error
}

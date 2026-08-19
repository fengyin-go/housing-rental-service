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
	DeleteBill(id string) error
	// TransitionBillStatus 在写锁内原子地完成「读取-校验-写入」，
	// 将账单状态由 from 流转为 to。当前状态与 from 不符时返回 ErrConflict，
	// 供调用方判定是否为并发催收任务造成的重复流转。账单不存在返回 ErrNotFound。
	TransitionBillStatus(id, from, to string) (*model.Bill, error)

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

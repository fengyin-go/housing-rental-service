package store

import (
	"sync"

	"rental/internal/model"
)

// MemoryStore 基于内存的 Store 实现，线程安全。
type MemoryStore struct {
	mu         sync.RWMutex
	properties map[string]*model.Property
	tenants    map[string]*model.Tenant
	contracts  map[string]*model.Contract
	bills      map[string]*model.Bill
	repairs    map[string]*model.Repair
	payments   map[string]*model.Payment
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		properties: make(map[string]*model.Property),
		tenants:    make(map[string]*model.Tenant),
		contracts:  make(map[string]*model.Contract),
		bills:      make(map[string]*model.Bill),
		repairs:    make(map[string]*model.Repair),
		payments:   make(map[string]*model.Payment),
	}
}

var _ Store = (*MemoryStore)(nil)

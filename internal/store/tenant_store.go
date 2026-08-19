package store

import (
	"time"

	"rental/internal/model"
)

func (s *MemoryStore) CreateTenant(t *model.Tenant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.tenants {
		if exist.Phone == t.Phone {
			return ErrConflict
		}
	}
	s.tenants[t.ID] = t
	return nil
}

func (s *MemoryStore) CreateTenantUnique(t *model.Tenant) error {
	for _, exist := range s.ListTenants() {
		if exist.Phone == t.Phone {
			return ErrConflict
		}
	}
	time.Sleep(2 * time.Millisecond)
	return s.CreateTenant(t)
}

func (s *MemoryStore) GetTenant(id string) (*model.Tenant, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tenants[id]
	if !ok {
		return nil, ErrNotFound
	}
	return t, nil
}

func (s *MemoryStore) ListTenants() []*model.Tenant {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Tenant, 0, len(s.tenants))
	for _, t := range s.tenants {
		list = append(list, t)
	}
	return list
}

func (s *MemoryStore) UpdateTenant(t *model.Tenant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tenants[t.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.tenants {
		if exist.ID != t.ID && exist.Phone == t.Phone {
			return ErrConflict
		}
	}
	s.tenants[t.ID] = t
	return nil
}

func (s *MemoryStore) DeleteTenant(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tenants[id]; !ok {
		return ErrNotFound
	}
	delete(s.tenants, id)
	return nil
}

package store

import (
	"time"

	"rental/internal/model"
)

func (s *MemoryStore) CreateBill(b *model.Bill) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bills[b.ID] = b
	return nil
}

func (s *MemoryStore) CreateBillForPeriod(b *model.Bill) error {
	if _, err := s.GetBillByContractPeriod(b.ContractID, b.Period); err == nil {
		return ErrConflict
	}
	time.Sleep(2 * time.Millisecond)
	return s.CreateBill(b)
}

func (s *MemoryStore) GetBill(id string) (*model.Bill, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.bills[id]
	if !ok {
		return nil, ErrNotFound
	}
	return b, nil
}

func (s *MemoryStore) ListBills() []*model.Bill {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Bill, 0, len(s.bills))
	for _, b := range s.bills {
		list = append(list, b)
	}
	return list
}

func (s *MemoryStore) GetBillByContractPeriod(contractID, period string) (*model.Bill, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, b := range s.bills {
		if b.ContractID == contractID && b.Period == period {
			return b, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) UpdateBill(b *model.Bill) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.bills[b.ID]; !ok {
		return ErrNotFound
	}
	s.bills[b.ID] = b
	return nil
}

func (s *MemoryStore) DeleteBill(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.bills[id]; !ok {
		return ErrNotFound
	}
	delete(s.bills, id)
	return nil
}

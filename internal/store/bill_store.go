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

func (s *MemoryStore) CreateUniqueBill(b *model.Bill) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.bills {
		if existing.UniqueKey() == b.UniqueKey() {
			return ErrConflict
		}
	}
	next := *b
	next.CreatedAt = time.Now()
	s.bills[b.ID] = &next
	return nil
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

func (s *MemoryStore) MarkContractBillsOverdue(contractID string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for _, b := range s.bills {
		if b.ContractID != contractID || !model.CanMarkBillOverdue(b) {
			continue
		}
		next := *b
		next.Status = model.BillOverdue
		s.bills[b.ID] = &next
		count++
	}
	return count, nil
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

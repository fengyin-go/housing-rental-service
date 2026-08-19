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

func (s *MemoryStore) UpdateBill(b *model.Bill) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.bills[b.ID]; !ok {
		return ErrNotFound
	}
	s.bills[b.ID] = b
	return nil
}

// TransitionBill 原子地把账单状态从 from 流转到 to。
// 仅当账单当前状态等于 from 时才更新（拷贝后改写，替换 map 条目），
// 返回流转后的账单副本与是否实际完成流转。
// 并发调用下至多一方完成流转，用于避免逾期批处理重复计数。
func (s *MemoryStore) TransitionBill(id, from, to string) (*model.Bill, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.bills[id]
	if !ok {
		return nil, false, ErrNotFound
	}
	if b.Status != from {
		return nil, false, nil
	}
	next := *b
	next.Status = to
	s.bills[id] = &next
	return &next, true, nil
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

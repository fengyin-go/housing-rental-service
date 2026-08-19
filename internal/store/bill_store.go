package store

import "rental/internal/model"

func (s *MemoryStore) CreateBill(b *model.Bill) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bills[b.ID] = b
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

func (s *MemoryStore) DeleteBill(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.bills[id]; !ok {
		return ErrNotFound
	}
	delete(s.bills, id)
	return nil
}

// TransitionBillStatus 在写锁内原子地完成「读取-校验-写入」，
// 将账单状态由 from 流转为 to。当前状态与 from 不符时返回 ErrConflict，
// 供调用方判定是否为并发催收任务造成的重复流转。账单不存在返回 ErrNotFound。
func (s *MemoryStore) TransitionBillStatus(id, from, to string) (*model.Bill, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.bills[id]
	if !ok {
		return nil, ErrNotFound
	}
	if b.Status != from {
		return nil, ErrConflict
	}
	b.Status = to
	return b, nil
}

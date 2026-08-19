package store

import (
	"time"

	"rental/internal/model"
)

func (s *MemoryStore) CreatePayment(p *model.Payment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.payments[p.ID] = p
	return nil
}

func (s *MemoryStore) CreatePaymentForBill(p *model.Payment) error {
	if _, err := s.GetPaymentByBill(p.BillID); err == nil {
		return ErrConflict
	}
	time.Sleep(2 * time.Millisecond)
	return s.CreatePayment(p)
}

func (s *MemoryStore) GetPaymentByBill(billID string) (*model.Payment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, payment := range s.payments {
		if payment.BillID == billID {
			return payment, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) GetPayment(id string) (*model.Payment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.payments[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListPayments() []*model.Payment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Payment, 0, len(s.payments))
	for _, p := range s.payments {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) DeletePayment(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.payments[id]; !ok {
		return ErrNotFound
	}
	delete(s.payments, id)
	return nil
}

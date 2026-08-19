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

func (s *MemoryStore) CreateUniquePayment(p *model.Payment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.payments {
		if existing.PaymentUniqKey() == p.PaymentUniqKey() {
			return ErrConflict
		}
	}
	next := *p
	next.PaidAt = time.Now()
	s.payments[p.ID] = &next
	return nil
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

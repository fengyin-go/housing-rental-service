package store

import "rental/internal/model"

func (s *MemoryStore) CreateRepair(r *model.Repair) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.repairs[r.ID] = cloneRepair(r)
	return nil
}

func (s *MemoryStore) GetRepair(id string) (*model.Repair, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.repairs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneRepair(r), nil
}

func (s *MemoryStore) ListRepairs() []*model.Repair {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Repair, 0, len(s.repairs))
	for _, r := range s.repairs {
		list = append(list, cloneRepair(r))
	}
	return list
}

func (s *MemoryStore) UpdateRepair(r *model.Repair) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.repairs[r.ID]; !ok {
		return ErrNotFound
	}
	s.repairs[r.ID] = cloneRepair(r)
	return nil
}

func (s *MemoryStore) DeleteRepair(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.repairs[id]; !ok {
		return ErrNotFound
	}
	delete(s.repairs, id)
	return nil
}

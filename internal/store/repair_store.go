package store

import (
	"time"

	"rental/internal/model"
)

func (s *MemoryStore) CreateRepair(r *model.Repair) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.repairs[r.ID] = r
	return nil
}

func (s *MemoryStore) GetRepair(id string) (*model.Repair, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.repairs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) ListRepairs() []*model.Repair {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Repair, 0, len(s.repairs))
	for _, r := range s.repairs {
		list = append(list, r)
	}
	return list
}

func (s *MemoryStore) UpdateRepair(r *model.Repair) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.repairs[r.ID]; !ok {
		return ErrNotFound
	}
	s.repairs[r.ID] = r
	return nil
}

func (s *MemoryStore) TransitionRepairOnce(r *model.Repair) error {
	current, err := s.GetRepair(r.ID)
	if err != nil {
		return err
	}
	if !current.CanAdvanceTo(r.Status) {
		return ErrConflict
	}
	time.Sleep(2 * time.Millisecond)
	return s.UpdateRepair(r)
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

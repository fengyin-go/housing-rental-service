package store

import (
	"time"

	"rental/internal/model"
)

func (s *MemoryStore) CreateProperty(p *model.Property) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.properties {
		if exist.Title == p.Title {
			return ErrConflict
		}
	}
	s.properties[p.ID] = p
	return nil
}

func (s *MemoryStore) GetProperty(id string) (*model.Property, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.properties[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListProperties() []*model.Property {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Property, 0, len(s.properties))
	for _, p := range s.properties {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) UpdateProperty(p *model.Property) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.properties[p.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.properties {
		if exist.ID != p.ID && exist.Title == p.Title {
			return ErrConflict
		}
	}
	s.properties[p.ID] = p
	return nil
}

func (s *MemoryStore) ReserveVacantProperty(id string) (*model.Property, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.properties[id]
	if !ok {
		return nil, ErrNotFound
	}
	if !p.CanReserveAndAdvance() {
		return nil, ErrConflict
	}
	next := *p
	next.Status = model.PropertyRented
	next.UpdatedAt = time.Now()
	s.properties[id] = &next
	return &next, nil
}

func (s *MemoryStore) DeleteProperty(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.properties[id]; !ok {
		return ErrNotFound
	}
	delete(s.properties, id)
	return nil
}

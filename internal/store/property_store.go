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

func (s *MemoryStore) ReserveProperty(id string) (*model.Property, error) {
	p, err := s.GetProperty(id)
	if err != nil {
		return nil, err
	}
	if !p.CanReserve() {
		return nil, ErrConflict
	}
	time.Sleep(2 * time.Millisecond)
	p.Status = model.PropertyRented
	p.UpdatedAt = time.Now()
	if err := s.UpdateProperty(p); err != nil {
		return nil, err
	}
	return p, nil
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

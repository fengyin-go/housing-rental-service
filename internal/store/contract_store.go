package store

import "rental/internal/model"

func (s *MemoryStore) CreateContract(c *model.Contract) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.contracts[c.ID] = cloneContract(c)
	return nil
}

func (s *MemoryStore) GetContract(id string) (*model.Contract, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.contracts[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneContract(c), nil
}

func (s *MemoryStore) ListContracts() []*model.Contract {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Contract, 0, len(s.contracts))
	for _, c := range s.contracts {
		list = append(list, cloneContract(c))
	}
	return list
}

func (s *MemoryStore) ListContractsByProperty(propertyID string) []*model.Contract {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Contract, 0)
	for _, c := range s.contracts {
		if c.PropertyID == propertyID {
			list = append(list, cloneContract(c))
		}
	}
	return list
}

func (s *MemoryStore) UpdateContract(c *model.Contract) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.contracts[c.ID]; !ok {
		return ErrNotFound
	}
	s.contracts[c.ID] = cloneContract(c)
	return nil
}

func (s *MemoryStore) DeleteContract(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.contracts[id]; !ok {
		return ErrNotFound
	}
	delete(s.contracts, id)
	return nil
}

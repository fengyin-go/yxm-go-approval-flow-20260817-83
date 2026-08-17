package store

import (
	"approval/internal/model"
)

func (s *MemoryStore) CreateRequest(r *model.Request) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests[r.ID] = r
	return nil
}

func (s *MemoryStore) GetRequest(id string) (*model.Request, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.requests[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r.Clone(), nil
}

func (s *MemoryStore) ListRequests() []*model.Request {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Request, 0, len(s.requests))
	for _, r := range s.requests {
		list = append(list, r.Clone())
	}
	return list
}

func (s *MemoryStore) UpdateRequest(r *model.Request) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.requests[r.ID]; !ok {
		return ErrNotFound
	}
	s.requests[r.ID] = r
	return nil
}

func (s *MemoryStore) DeleteRequest(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.requests[id]; !ok {
		return ErrNotFound
	}
	delete(s.requests, id)
	return nil
}

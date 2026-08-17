package store

import (
	"approval/internal/model"
)

func (s *MemoryStore) CreateRecord(r *model.Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records[r.ID] = r
	return nil
}

func (s *MemoryStore) GetRecord(id string) (*model.Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.records[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) ListRecords() []*model.Record {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Record, 0, len(s.records))
	for _, r := range s.records {
		list = append(list, r)
	}
	return list
}

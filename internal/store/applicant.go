package store

import (
	"approval/internal/model"
)

func (s *MemoryStore) CreateApplicant(a *model.Applicant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.applicants {
		if exist.Email == a.Email {
			return ErrConflict
		}
	}
	s.applicants[a.ID] = a
	return nil
}

func (s *MemoryStore) GetApplicant(id string) (*model.Applicant, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.applicants[id]
	if !ok {
		return nil, ErrNotFound
	}
	return a, nil
}

func (s *MemoryStore) ListApplicants() []*model.Applicant {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Applicant, 0, len(s.applicants))
	for _, a := range s.applicants {
		list = append(list, a)
	}
	return list
}

func (s *MemoryStore) UpdateApplicant(a *model.Applicant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.applicants[a.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.applicants {
		if exist.ID != a.ID && exist.Email == a.Email {
			return ErrConflict
		}
	}
	s.applicants[a.ID] = a
	return nil
}

func (s *MemoryStore) DeleteApplicant(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.applicants[id]; !ok {
		return ErrNotFound
	}
	delete(s.applicants, id)
	return nil
}

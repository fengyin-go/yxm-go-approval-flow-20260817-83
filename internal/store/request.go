package store

import (
	"approval/internal/model"
)

// cloneRequest 返回 r 的值副本。存储层对外只暴露副本，避免调用方直接持有
// 内部指针后修改字段，从而污染存储状态或与并发写产生数据竞争。
func cloneRequest(r *model.Request) *model.Request {
	if r == nil {
		return nil
	}
	cp := *r
	return &cp
}

func (s *MemoryStore) CreateRequest(r *model.Request) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests[r.ID] = cloneRequest(r)
	return nil
}

func (s *MemoryStore) GetRequest(id string) (*model.Request, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.requests[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneRequest(r), nil
}

func (s *MemoryStore) ListRequests() []*model.Request {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Request, 0, len(s.requests))
	for _, r := range s.requests {
		list = append(list, cloneRequest(r))
	}
	return list
}

func (s *MemoryStore) UpdateRequest(r *model.Request) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.requests[r.ID]; !ok {
		return ErrNotFound
	}
	s.requests[r.ID] = cloneRequest(r)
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

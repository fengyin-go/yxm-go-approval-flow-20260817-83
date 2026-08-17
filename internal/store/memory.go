package store

import (
	"sync"

	"approval/internal/model"
)

// MemoryStore 基于内存的 Store 实现，使用读写锁保证并发安全。
type MemoryStore struct {
	mu            sync.RWMutex
	departments   map[string]*model.Department
	applicants    map[string]*model.Applicant
	templates     map[string]*model.Template
	nodes         map[string]*model.Node
	requests      map[string]*model.Request
	records       map[string]*model.Record
	notifications map[string]*model.Notification
}

func cloneRequest(r *model.Request) *model.Request {
	return r.Clone()
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		departments:   make(map[string]*model.Department),
		applicants:    make(map[string]*model.Applicant),
		templates:     make(map[string]*model.Template),
		nodes:         make(map[string]*model.Node),
		requests:      make(map[string]*model.Request),
		records:       make(map[string]*model.Record),
		notifications: make(map[string]*model.Notification),
	}
}

var _ Store = (*MemoryStore)(nil)

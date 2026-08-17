package service

import (
	"sort"
	"time"

	"approval/internal/model"
	"approval/pkg/idgen"
)

func (s *Service) CreateDepartment(input model.Department) (*model.Department, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	d := &model.Department{
		ID:          idgen.Hex(),
		Name:        input.Name,
		Description: input.Description,
		CreatedAt:   time.Now(),
	}
	if err := s.store.CreateDepartment(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) GetDepartment(id string) (*model.Department, error) {
	return s.store.GetDepartment(id)
}

func (s *Service) ListDepartments(page, size int) ([]*model.Department, int, error) {
	all := s.store.ListDepartments()
	sort.Slice(all, func(i, j int) bool { return all[i].CreatedAt.After(all[j].CreatedAt) })
	total := len(all)
	start := (page - 1) * size
	if start >= total {
		return []*model.Department{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return all[start:end], total, nil
}

func (s *Service) UpdateDepartment(id string, input model.Department) (*model.Department, error) {
	existing, err := s.store.GetDepartment(id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		existing.Name = input.Name
	}
	if input.Description != "" {
		existing.Description = input.Description
	}
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateDepartment(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteDepartment(id string) error {
	// 跨实体校验：仍有申请人属于该部门时不允许删除
	for _, a := range s.store.ListApplicants() {
		if a.DepartmentID == id {
			return model.NewValidationError("department", "该部门下仍有申请人，无法删除")
		}
	}
	return s.store.DeleteDepartment(id)
}

package service

import (
	"sort"
	"time"

	"approval/internal/model"
	"approval/pkg/idgen"
)

func (s *Service) CreateApplicant(input model.Applicant) (*model.Applicant, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	// 跨实体校验：部门必须存在
	if _, err := s.store.GetDepartment(input.DepartmentID); err != nil {
		return nil, err
	}
	now := time.Now()
	a := &model.Applicant{
		ID:           idgen.Hex(),
		Name:         input.Name,
		Email:        input.Email,
		DepartmentID: input.DepartmentID,
		Title:        input.Title,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.store.CreateApplicant(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) GetApplicant(id string) (*model.Applicant, error) {
	return s.store.GetApplicant(id)
}

func (s *Service) ListApplicants(filter model.ApplicantFilter, page, size int) ([]*model.Applicant, int, error) {
	all := s.store.ListApplicants()
	matched := make([]*model.Applicant, 0, len(all))
	for _, a := range all {
		if filter.Match(a) {
			matched = append(matched, a)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Applicant{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateApplicant(id string, input model.Applicant) (*model.Applicant, error) {
	existing, err := s.store.GetApplicant(id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		existing.Name = input.Name
	}
	if input.Email != "" {
		existing.Email = input.Email
	}
	if input.DepartmentID != "" {
		if _, err := s.store.GetDepartment(input.DepartmentID); err != nil {
			return nil, err
		}
		existing.DepartmentID = input.DepartmentID
	}
	if input.Title != "" {
		existing.Title = input.Title
	}
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateApplicant(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteApplicant(id string) error {
	// 跨实体校验：存在进行中的审批单时不允许删除
	for _, r := range s.store.ListRequests() {
		if r.ApplicantID == id && !model.IsTerminalRequest(r.Status) {
			return model.NewValidationError("applicant", "该申请人存在进行中的审批单，无法删除")
		}
	}
	return s.store.DeleteApplicant(id)
}

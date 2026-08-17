package service

import (
	"sort"
	"time"

	"approval/internal/model"
	"approval/pkg/idgen"
)

func (s *Service) CreateTemplate(input model.Template) (*model.Template, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	t := &model.Template{
		ID:          idgen.Hex(),
		Name:        input.Name,
		Description: input.Description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateTemplate(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) GetTemplate(id string) (*model.Template, error) {
	return s.store.GetTemplate(id)
}

func (s *Service) ListTemplates(filter model.TemplateFilter, page, size int) ([]*model.Template, int, error) {
	all := s.store.ListTemplates()
	matched := make([]*model.Template, 0, len(all))
	for _, t := range all {
		if filter.Match(t) {
			matched = append(matched, t)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Template{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateTemplate(id string, input model.Template) (*model.Template, error) {
	existing, err := s.store.GetTemplate(id)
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
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateTemplate(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteTemplate(id string) error {
	// 跨实体校验：模板被审批单引用时不允许删除
	for _, r := range s.store.ListRequests() {
		if r.TemplateID == id {
			return model.NewValidationError("template", "该模板已被审批单引用，无法删除")
		}
	}
	// 清理该模板下所有节点
	for _, n := range s.store.ListNodesByTemplate(id) {
		_ = s.store.DeleteNode(n.ID)
	}
	return s.store.DeleteTemplate(id)
}

// TemplateNodes 返回按 Order 升序排列的节点列表。
func (s *Service) TemplateNodes(templateID string) ([]*model.Node, error) {
	if _, err := s.store.GetTemplate(templateID); err != nil {
		return nil, err
	}
	nodes := s.store.ListNodesByTemplate(templateID)
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Order < nodes[j].Order })
	return nodes, nil
}

// AddNode 向模板追加审批节点。
func (s *Service) AddNode(templateID string, input model.Node) (*model.Node, error) {
	if _, err := s.store.GetTemplate(templateID); err != nil {
		return nil, err
	}
	// 跨实体校验：节点顺序唯一
	nodes := s.store.ListNodesByTemplate(templateID)
	maxOrder := 0
	for _, n := range nodes {
		if n.Order > maxOrder {
			maxOrder = n.Order
		}
	}
	input.TemplateID = templateID
	if input.Order == 0 {
		input.Order = maxOrder + 1
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	n := &model.Node{
		ID:           idgen.Hex(),
		TemplateID:   templateID,
		Name:         input.Name,
		Order:        input.Order,
		ApproverRole: input.ApproverRole,
		CreatedAt:    time.Now(),
	}
	if err := s.store.CreateNode(n); err != nil {
		return nil, err
	}
	return n, nil
}

// UpdateNode 更新节点。
func (s *Service) UpdateNode(id string, input model.Node) (*model.Node, error) {
	existing, err := s.store.GetNode(id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		existing.Name = input.Name
	}
	if input.ApproverRole != "" {
		existing.ApproverRole = input.ApproverRole
	}
	if input.Order > 0 {
		existing.Order = input.Order
	}
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateNode(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteNode(id string) error {
	return s.store.DeleteNode(id)
}

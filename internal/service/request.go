package service

import (
	"sort"
	"time"

	"approval/internal/model"
	"approval/internal/store"
	"approval/pkg/idgen"
)

// CreateRequest 创建审批单（初始为草稿状态）。
func (s *Service) CreateRequest(input model.Request) (*model.Request, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	// 跨实体校验：模板必须存在且至少有一个节点
	nodes, err := s.TemplateNodes(input.TemplateID)
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		return nil, model.NewValidationError("template_id", "该模板尚未配置审批节点")
	}
	// 跨实体校验：申请人必须存在
	if _, err := s.store.GetApplicant(input.ApplicantID); err != nil {
		return nil, err
	}
	now := time.Now()
	r := &model.Request{
		ID:          idgen.Hex(),
		Title:       input.Title,
		TemplateID:  input.TemplateID,
		ApplicantID: input.ApplicantID,
		Content:     input.Content,
		Priority:    input.Priority,
		Deadline:    input.Deadline,
		Status:      model.RequestDraft,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateRequest(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) GetRequest(id string) (*model.Request, error) {
	return s.store.GetRequest(id)
}

func (s *Service) ListRequests(filter model.RequestFilter, page, size int) ([]*model.Request, int, error) {
	all := s.store.ListRequests()
	matched := make([]*model.Request, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Request{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateRequest 仅在草稿状态下允许修改。
func (s *Service) UpdateRequest(id string, input model.Request) (*model.Request, error) {
	existing, err := s.store.GetRequest(id)
	if err != nil {
		return nil, err
	}
	if existing.Status != model.RequestDraft {
		return nil, model.NewValidationError("status", "仅草稿状态可编辑")
	}
	if input.Title != "" {
		existing.Title = input.Title
	}
	if input.Content != "" {
		existing.Content = input.Content
	}
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateRequest(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteRequest(id string) error {
	return s.store.DeleteRequest(id)
}

// SubmitRequest 提交审批单：draft -> pending，进入第一个节点。
func (s *Service) SubmitRequest(id string) (*model.Request, error) {
	r, err := s.store.GetRequest(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionRequest(r.Status, model.RequestPending) {
		return nil, store.ErrConflict
	}
	nodes, err := s.TemplateNodes(r.TemplateID)
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		return nil, model.NewValidationError("template", "模板未配置审批节点")
	}
	now := time.Now()
	r.Status = model.RequestPending
	r.CurrentOrder = nodes[0].Order
	r.UpdatedAt = now
	if err := s.store.UpdateRequest(r); err != nil {
		return nil, err
	}
	// 落一条提交记录
	rec := &model.Record{
		ID:        idgen.Hex(),
		RequestID: r.ID,
		NodeID:    nodes[0].ID,
		Action:    model.RecordActionSubmit,
		CreatedAt: now,
	}
	if err := s.store.CreateRecord(rec); err != nil {
		return nil, err
	}
	s.notify(r.ApplicantID, r.ID, model.NotificationSubmitted, "审批单已提交，进入审批流程："+r.Title)
	return r, nil
}

// ApproveRequest 在当前节点通过审批；到最后一个节点则整单通过。
func (s *Service) ApproveRequest(id, approverID, comment string) (*model.Request, error) {
	r, err := s.store.GetRequest(id)
	if err != nil {
		return nil, err
	}
	if r.Status != model.RequestPending {
		return nil, store.ErrConflict
	}
	nodes, err := s.TemplateNodes(r.TemplateID)
	if err != nil {
		return nil, err
	}
	// 找到当前节点
	idx := -1
	for i, n := range nodes {
		if n.Order == r.CurrentOrder {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, model.NewValidationError("current_order", "当前节点不存在")
	}
	now := time.Now()
	currentNode := nodes[idx]

	rec := &model.Record{
		ID:         idgen.Hex(),
		RequestID:  r.ID,
		NodeID:     currentNode.ID,
		ApproverID: approverID,
		Action:     model.RecordActionApprove,
		Comment:    comment,
		CreatedAt:  now,
	}
	if err := s.store.CreateRecord(rec); err != nil {
		return nil, err
	}

	if idx == len(nodes)-1 {
		// 最后一个节点通过 -> 整单通过
		r.Status = model.RequestApproved
		r.FinishedAt = &now
	} else {
		r.CurrentOrder = nodes[idx+1].Order
	}
	r.UpdatedAt = now
	if err := s.store.UpdateRequest(r); err != nil {
		return nil, err
	}
	if r.Status == model.RequestApproved {
		s.notify(r.ApplicantID, r.ID, model.NotificationApproved, "您的审批单已通过："+r.Title)
	} else {
		s.notify(r.ApplicantID, r.ID, model.NotificationReminder, "您的审批单已流转至下一节点："+r.Title)
	}
	return r, nil
}

// RejectRequest 驳回审批单：pending -> rejected。
func (s *Service) RejectRequest(id, approverID, comment string) (*model.Request, error) {
	r, err := s.store.GetRequest(id)
	if err != nil {
		return nil, err
	}
	if r.Status != model.RequestPending {
		return nil, store.ErrConflict
	}
	nodes, err := s.TemplateNodes(r.TemplateID)
	if err != nil {
		return nil, err
	}
	var currentNodeID string
	for _, n := range nodes {
		if n.Order == r.CurrentOrder {
			currentNodeID = n.ID
			break
		}
	}
	if currentNodeID == "" {
		return nil, model.NewValidationError("current_order", "当前节点不存在")
	}
	if !model.CanTransitionRequest(r.Status, model.RequestRejected) {
		return nil, store.ErrConflict
	}
	now := time.Now()
	r.Status = model.RequestRejected
	r.FinishedAt = &now
	r.UpdatedAt = now
	if err := s.store.UpdateRequest(r); err != nil {
		return nil, err
	}
	rec := &model.Record{
		ID:         idgen.Hex(),
		RequestID:  r.ID,
		NodeID:     currentNodeID,
		ApproverID: approverID,
		Action:     model.RecordActionReject,
		Comment:    comment,
		CreatedAt:  now,
	}
	if err := s.store.CreateRecord(rec); err != nil {
		return nil, err
	}
	s.notify(r.ApplicantID, r.ID, model.NotificationRejected, "您的审批单被驳回："+r.Title)
	return r, nil
}

// CancelRequest 撤销草稿：draft -> canceled。
func (s *Service) CancelRequest(id string) (*model.Request, error) {
	r, err := s.store.GetRequest(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionRequest(r.Status, model.RequestCanceled) {
		return nil, store.ErrConflict
	}
	now := time.Now()
	r.Status = model.RequestCanceled
	r.FinishedAt = &now
	r.UpdatedAt = now
	if err := s.store.UpdateRequest(r); err != nil {
		return nil, err
	}
	return r, nil
}

// WithdrawRequest 撤回审批单：pending -> draft，回到草稿状态。
func (s *Service) WithdrawRequest(id string) (*model.Request, error) {
	r, err := s.store.GetRequest(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionRequest(r.Status, model.RequestDraft) {
		return nil, store.ErrConflict
	}
	r.Status = model.RequestDraft
	r.CurrentOrder = 0
	r.UpdatedAt = time.Now()
	if err := s.store.UpdateRequest(r); err != nil {
		return nil, err
	}
	s.notify(r.ApplicantID, r.ID, model.NotificationReminder, "审批单已撤回："+r.Title)
	return r, nil
}

// TransferRequest 转交审批单：将当前节点的审批转交给另一位审批人。
func (s *Service) TransferRequest(id, fromApproverID, toApproverID, comment string) (*model.Request, error) {
	r, err := s.store.GetRequest(id)
	if err != nil {
		return nil, err
	}
	if r.Status != model.RequestPending {
		return nil, store.ErrConflict
	}
	nodes, err := s.TemplateNodes(r.TemplateID)
	if err != nil {
		return nil, err
	}
	var currentNode *model.Node
	for _, n := range nodes {
		if n.Order == r.CurrentOrder {
			currentNode = n
			break
		}
	}
	if currentNode == nil {
		return nil, model.NewValidationError("current_order", "当前节点不存在")
	}
	now := time.Now()
	rec := &model.Record{
		ID:         idgen.Hex(),
		RequestID:  r.ID,
		NodeID:     currentNode.ID,
		ApproverID: fromApproverID,
		Action:     model.RecordActionTransfer,
		Comment:    "转交给 " + toApproverID + "：" + comment,
		CreatedAt:  now,
	}
	if err := s.store.CreateRecord(rec); err != nil {
		return nil, err
	}
	s.notify(r.ApplicantID, r.ID, model.NotificationReminder, "审批单已转交："+r.Title)
	return r, nil
}

// BatchSubmit 批量提交草稿审批单，返回成功数。
func (s *Service) BatchSubmit(ids []string) (int, error) {
	success := 0
	for _, id := range ids {
		if _, err := s.SubmitRequest(id); err == nil {
			success++
		}
	}
	return success, nil
}

// BatchApprove 批量通过审批单，返回成功数。
func (s *Service) BatchApprove(ids []string, approverID string) (int, error) {
	success := 0
	for _, id := range ids {
		if _, err := s.ApproveRequest(id, approverID, ""); err == nil {
			success++
		}
	}
	return success, nil
}

// BatchReject 批量驳回审批单，返回成功数。
func (s *Service) BatchReject(ids []string, approverID string) (int, error) {
	success := 0
	for _, id := range ids {
		if _, err := s.RejectRequest(id, approverID, ""); err == nil {
			success++
		}
	}
	return success, nil
}

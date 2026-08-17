package model

import (
	"strings"
	"time"
)

const (
	RequestDraft    = "draft"
	RequestPending  = "pending"
	RequestApproved = "approved"
	RequestRejected = "rejected"
	RequestCanceled = "canceled"
)

const (
	PriorityLow    = "low"
	PriorityNormal = "normal"
	PriorityHigh   = "high"
	PriorityUrgent = "urgent"
)

// requestTransitions 审批单状态机。
var requestTransitions = map[string]map[string]bool{
	RequestDraft:   {RequestPending: true, RequestRejected: true, RequestCanceled: true},
	RequestPending: {RequestApproved: true, RequestRejected: true, RequestDraft: true},
}

// CanTransitionRequest 判断审批单状态流转是否合法。
func CanTransitionRequest(from, to string) bool {
	if m, ok := requestTransitions[from]; ok {
		return m[to]
	}
	return false
}

// IsTerminal 判断是否为终态。
func IsTerminalRequest(status string) bool {
	return status == RequestApproved || status == RequestRejected || status == RequestCanceled
}

// Request 审批单。
type Request struct {
	ID           string     `json:"id"`
	Title        string     `json:"title"`
	TemplateID   string     `json:"template_id"`
	ApplicantID  string     `json:"applicant_id"`
	Content      string     `json:"content"`
	Priority     string     `json:"priority"`
	Deadline     *time.Time `json:"deadline,omitempty"`
	CurrentOrder int        `json:"current_order"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	FinishedAt   *time.Time `json:"finished_at,omitempty"`
}

func (r *Request) Clone() *Request {
	if r == nil {
		return nil
	}
	cp := *r
	if r.Deadline != nil {
		deadline := *r.Deadline
		cp.Deadline = &deadline
	}
	if r.FinishedAt != nil {
		finished := *r.FinishedAt
		cp.FinishedAt = &finished
	}
	return &cp
}

func (r *Request) Validate() error {
	r.Title = strings.TrimSpace(r.Title)
	r.Content = strings.TrimSpace(r.Content)
	if r.Title == "" {
		return NewValidationError("title", "标题不能为空")
	}
	if r.TemplateID == "" {
		return NewValidationError("template_id", "审批模板不能为空")
	}
	if r.ApplicantID == "" {
		return NewValidationError("applicant_id", "申请人不能为空")
	}
	if r.Status == "" {
		r.Status = RequestDraft
	}
	if r.Status != RequestDraft && r.Status != RequestPending &&
		r.Status != RequestApproved && r.Status != RequestRejected && r.Status != RequestCanceled {
		return NewValidationError("status", "审批单状态不合法")
	}
	if r.Priority == "" {
		r.Priority = PriorityNormal
	}
	if r.Priority != PriorityLow && r.Priority != PriorityNormal &&
		r.Priority != PriorityHigh && r.Priority != PriorityUrgent {
		return NewValidationError("priority", "优先级不合法")
	}
	return nil
}

// Overdue 判断审批单是否已超过截止时间（对进行中状态有意义）。
func (r *Request) Overdue(now time.Time) bool {
	if r.Deadline == nil {
		return false
	}
	return now.After(*r.Deadline)
}

type RequestFilter struct {
	Status      string
	TemplateID  string
	ApplicantID string
	Keyword     string
}

func (f RequestFilter) Match(r *Request) bool {
	if f.Status != "" && r.Status != f.Status {
		return false
	}
	if f.TemplateID != "" && r.TemplateID != f.TemplateID {
		return false
	}
	if f.ApplicantID != "" && r.ApplicantID != f.ApplicantID {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(r.Title), k) {
			return false
		}
	}
	return true
}

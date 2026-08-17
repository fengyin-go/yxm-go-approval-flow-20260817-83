package model

import (
	"strings"
	"time"
)

const (
	RecordActionSubmit   = "submit"
	RecordActionApprove  = "approve"
	RecordActionReject   = "reject"
	RecordActionTransfer = "transfer"
	RecordActionWithdraw  = "withdraw"
)

// Record 审批记录，每次提交/通过/驳回都落一条。
type Record struct {
	ID         string    `json:"id"`
	RequestID  string    `json:"request_id"`
	NodeID     string    `json:"node_id"`
	ApproverID string    `json:"approver_id"`
	Action     string    `json:"action"`
	Comment    string    `json:"comment"`
	CreatedAt  time.Time `json:"created_at"`
}

func (r *Record) Validate() error {
	r.RequestID = strings.TrimSpace(r.RequestID)
	r.Comment = strings.TrimSpace(r.Comment)
	if r.RequestID == "" {
		return NewValidationError("request_id", "审批单不能为空")
	}
	if r.Action == "" {
		r.Action = RecordActionSubmit
	}
	if r.Action != RecordActionSubmit && r.Action != RecordActionApprove &&
		r.Action != RecordActionReject && r.Action != RecordActionTransfer && r.Action != RecordActionWithdraw {
		return NewValidationError("action", "审批动作不合法")
	}
	return nil
}

type RecordFilter struct {
	RequestID  string
	ApproverID string
	Action     string
}

func (f RecordFilter) Match(r *Record) bool {
	if f.RequestID != "" && r.RequestID != f.RequestID {
		return false
	}
	if f.ApproverID != "" && r.ApproverID != f.ApproverID {
		return false
	}
	if f.Action != "" && r.Action != f.Action {
		return false
	}
	return true
}

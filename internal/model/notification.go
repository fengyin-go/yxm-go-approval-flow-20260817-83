package model

import (
	"strings"
	"time"
)

const (
	NotificationSubmitted = "submitted"
	NotificationApproved  = "approved"
	NotificationRejected  = "rejected"
	NotificationReminder  = "reminder"
)

// Notification 审批通知，随审批流转自动生成。
type Notification struct {
	ID          string    `json:"id"`
	RequestID   string    `json:"request_id"`
	RecipientID string    `json:"recipient_id"`
	Type        string    `json:"type"`
	Message     string    `json:"message"`
	Read        bool      `json:"read"`
	CreatedAt   time.Time `json:"created_at"`
}

func (n *Notification) IsTerminal() bool {
	return n.Type == NotificationApproved || n.Type == NotificationRejected
}

func (n *Notification) Validate() error {
	n.RecipientID = strings.TrimSpace(n.RecipientID)
	n.Message = strings.TrimSpace(n.Message)
	if n.RecipientID == "" {
		return NewValidationError("recipient_id", "接收人不能为空")
	}
	if n.Type == "" {
		n.Type = NotificationReminder
	}
	if n.Type != NotificationSubmitted && n.Type != NotificationApproved &&
		n.Type != NotificationRejected && n.Type != NotificationReminder {
		return NewValidationError("type", "通知类型不合法")
	}
	return nil
}

type NotificationFilter struct {
	RecipientID string
	Read        *bool
}

func (f NotificationFilter) Match(n *Notification) bool {
	if f.RecipientID != "" && n.RecipientID != f.RecipientID {
		return false
	}
	if f.Read != nil && n.Read != *f.Read {
		return false
	}
	return true
}

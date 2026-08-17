package model

import (
	"strings"
	"time"
)

// Node 审批节点，属于某个模板，按 Order 升序构成审批链路。
type Node struct {
	ID           string    `json:"id"`
	TemplateID   string    `json:"template_id"`
	Name         string    `json:"name"`
	Order        int       `json:"order"`
	ApproverRole string    `json:"approver_role"`
	CreatedAt    time.Time `json:"created_at"`
}

func (n *Node) Validate() error {
	n.Name = strings.TrimSpace(n.Name)
	if n.TemplateID == "" {
		return NewValidationError("template_id", "所属模板不能为空")
	}
	if n.Name == "" {
		return NewValidationError("name", "节点名称不能为空")
	}
	if n.Order < 1 {
		return NewValidationError("order", "节点顺序必须从 1 开始")
	}
	return nil
}

package model

import (
	"strings"
	"time"
)

// Template 审批模板，定义审批流程的节点序列。
type Template struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (t *Template) Validate() error {
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" {
		return NewValidationError("name", "模板名称不能为空")
	}
	t.Description = strings.TrimSpace(t.Description)
	return nil
}

type TemplateFilter struct {
	Keyword string
}

func (f TemplateFilter) Match(t *Template) bool {
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(t.Name), k) {
			return false
		}
	}
	return true
}

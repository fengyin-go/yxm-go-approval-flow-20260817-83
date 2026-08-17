package model

import (
	"strings"
	"time"
)

// Applicant 申请人（员工）。
type Applicant struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	DepartmentID string    `json:"department_id"`
	Title        string    `json:"title"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (a *Applicant) Validate() error {
	a.Name = strings.TrimSpace(a.Name)
	a.Email = strings.TrimSpace(a.Email)
	a.Title = strings.TrimSpace(a.Title)
	if a.Name == "" {
		return NewValidationError("name", "姓名不能为空")
	}
	if a.Email == "" {
		return NewValidationError("email", "邮箱不能为空")
	}
	if a.DepartmentID == "" {
		return NewValidationError("department_id", "所属部门不能为空")
	}
	return nil
}

type ApplicantFilter struct {
	DepartmentID string
	Keyword      string
}

func (f ApplicantFilter) Match(a *Applicant) bool {
	if f.DepartmentID != "" && a.DepartmentID != f.DepartmentID {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(a.Name), k) &&
			!strings.Contains(strings.ToLower(a.Email), k) {
			return false
		}
	}
	return true
}

// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"approval/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// 部门
	CreateDepartment(d *model.Department) error
	GetDepartment(id string) (*model.Department, error)
	GetDepartmentByName(name string) (*model.Department, error)
	ListDepartments() []*model.Department
	UpdateDepartment(d *model.Department) error
	DeleteDepartment(id string) error

	// 申请人
	CreateApplicant(a *model.Applicant) error
	GetApplicant(id string) (*model.Applicant, error)
	ListApplicants() []*model.Applicant
	UpdateApplicant(a *model.Applicant) error
	DeleteApplicant(id string) error

	// 模板
	CreateTemplate(t *model.Template) error
	GetTemplate(id string) (*model.Template, error)
	ListTemplates() []*model.Template
	UpdateTemplate(t *model.Template) error
	DeleteTemplate(id string) error

	// 节点
	CreateNode(n *model.Node) error
	GetNode(id string) (*model.Node, error)
	ListNodes() []*model.Node
	ListNodesByTemplate(templateID string) []*model.Node
	UpdateNode(n *model.Node) error
	DeleteNode(id string) error

	// 审批单
	CreateRequest(r *model.Request) error
	GetRequest(id string) (*model.Request, error)
	ListRequests() []*model.Request
	UpdateRequest(r *model.Request) error
	DeleteRequest(id string) error

	// 审批记录
	CreateRecord(r *model.Record) error
	GetRecord(id string) (*model.Record, error)
	ListRecords() []*model.Record

	// 通知
	CreateNotification(n *model.Notification) error
	GetNotification(id string) (*model.Notification, error)
	ListNotifications() []*model.Notification
	UpdateNotification(n *model.Notification) error
}

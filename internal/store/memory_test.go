package store

import (
	"testing"
	"time"

	"approval/internal/model"
)

func newTestStore() *MemoryStore { return NewMemoryStore() }

func TestDepartmentCRUD(t *testing.T) {
	s := newTestStore()
	d := &model.Department{ID: "d1", Name: "研发部"}
	if err := s.CreateDepartment(d); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.CreateDepartment(&model.Department{ID: "d2", Name: "研发部"}); err != ErrConflict {
		t.Fatalf("expect conflict, got %v", err)
	}
	got, err := s.GetDepartment("d1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "研发部" {
		t.Fatalf("name = %s", got.Name)
	}
	if _, err := s.GetDepartment("missing"); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	byName, err := s.GetDepartmentByName("研发部")
	if err != nil || byName.ID != "d1" {
		t.Fatalf("get by name: %v %v", byName, err)
	}
	if n := len(s.ListDepartments()); n != 1 {
		t.Fatalf("list len = %d, want 1", n)
	}
	got.Name = "平台研发部"
	if err := s.UpdateDepartment(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteDepartment("d1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := s.DeleteDepartment("d1"); err != ErrNotFound {
		t.Fatalf("expect not found on re-delete, got %v", err)
	}
}

func TestApplicantCRUD(t *testing.T) {
	s := newTestStore()
	a := &model.Applicant{ID: "a1", Name: "张三", Email: "zhang@example.com", DepartmentID: "d1"}
	if err := s.CreateApplicant(a); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.CreateApplicant(&model.Applicant{ID: "a2", Name: "李四", Email: "zhang@example.com", DepartmentID: "d1"}); err != ErrConflict {
		t.Fatalf("expect conflict by email, got %v", err)
	}
	got, err := s.GetApplicant("a1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Email != "zhang@example.com" {
		t.Fatalf("email = %s", got.Email)
	}
	got.Title = "高级工程师"
	if err := s.UpdateApplicant(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteApplicant("a1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetApplicant("a1"); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
}

func TestTemplateCRUD(t *testing.T) {
	s := newTestStore()
	tmpl := &model.Template{ID: "t1", Name: "报销审批"}
	if err := s.CreateTemplate(tmpl); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.CreateTemplate(&model.Template{ID: "t2", Name: "报销审批"}); err != ErrConflict {
		t.Fatalf("expect conflict, got %v", err)
	}
	got, err := s.GetTemplate("t1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	got.Description = "差旅报销流程"
	if err := s.UpdateTemplate(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteTemplate("t1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetTemplate("t1"); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
}

func TestNodeCRUD(t *testing.T) {
	s := newTestStore()
	n1 := &model.Node{ID: "n1", TemplateID: "t1", Name: "直属主管", Order: 1}
	if err := s.CreateNode(n1); err != nil {
		t.Fatalf("create: %v", err)
	}
	// 同模板同顺序冲突
	if err := s.CreateNode(&model.Node{ID: "n2", TemplateID: "t1", Name: "财务", Order: 1}); err != ErrConflict {
		t.Fatalf("expect conflict by order, got %v", err)
	}
	if err := s.CreateNode(&model.Node{ID: "n3", TemplateID: "t1", Name: "财务", Order: 2}); err != nil {
		t.Fatalf("create n3: %v", err)
	}
	byTemplate := s.ListNodesByTemplate("t1")
	if len(byTemplate) != 2 {
		t.Fatalf("by template len = %d, want 2", len(byTemplate))
	}
	n3, _ := s.GetNode("n3")
	n3.Name = "财务审批"
	if err := s.UpdateNode(n3); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteNode("n1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetNode("n1"); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
}

func TestRequestCRUD(t *testing.T) {
	s := newTestStore()
	r := &model.Request{ID: "r1", Title: "采购申请", TemplateID: "t1", ApplicantID: "a1", Status: model.RequestDraft}
	if err := s.CreateRequest(r); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := s.GetRequest("r1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Status != model.RequestDraft {
		t.Fatalf("status = %s", got.Status)
	}
	got.Status = model.RequestPending
	if err := s.UpdateRequest(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	if n := len(s.ListRequests()); n != 1 {
		t.Fatalf("list len = %d, want 1", n)
	}
	if err := s.DeleteRequest("r1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetRequest("r1"); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
}

func TestRecordAndNotificationCRUD(t *testing.T) {
	s := newTestStore()
	rec := &model.Record{ID: "rec1", RequestID: "r1", Action: model.RecordActionSubmit, CreatedAt: time.Now()}
	if err := s.CreateRecord(rec); err != nil {
		t.Fatalf("create record: %v", err)
	}
	if _, err := s.GetRecord("rec1"); err != nil {
		t.Fatalf("get record: %v", err)
	}
	if n := len(s.ListRecords()); n != 1 {
		t.Fatalf("record list len = %d", n)
	}

	n := &model.Notification{ID: "nf1", RequestID: "r1", RecipientID: "a1", Type: model.NotificationSubmitted}
	if err := s.CreateNotification(n); err != nil {
		t.Fatalf("create notification: %v", err)
	}
	got, err := s.GetNotification("nf1")
	if err != nil {
		t.Fatalf("get notification: %v", err)
	}
	got.Read = true
	if err := s.UpdateNotification(got); err != nil {
		t.Fatalf("update notification: %v", err)
	}
	if err := s.UpdateNotification(&model.Notification{ID: "missing"}); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	if n := len(s.ListNotifications()); n != 1 {
		t.Fatalf("notification list len = %d", n)
	}
}

func TestUpdateConflicts(t *testing.T) {
	s := newTestStore()

	// 部门同名更新冲突
	s.CreateDepartment(&model.Department{ID: "d1", Name: "研发部"})
	s.CreateDepartment(&model.Department{ID: "d2", Name: "产品部"})
	d2, _ := s.GetDepartment("d2")
	d2.Name = "研发部"
	if err := s.UpdateDepartment(d2); err != ErrConflict {
		t.Fatalf("department update conflict: got %v", err)
	}

	// 申请人邮箱更新冲突
	s.CreateApplicant(&model.Applicant{ID: "a1", Name: "张三", Email: "a@x.com", DepartmentID: "d1"})
	s.CreateApplicant(&model.Applicant{ID: "a2", Name: "李四", Email: "b@x.com", DepartmentID: "d1"})
	a2, _ := s.GetApplicant("a2")
	a2.Email = "a@x.com"
	if err := s.UpdateApplicant(a2); err != ErrConflict {
		t.Fatalf("applicant update conflict: got %v", err)
	}

	// 节点同模板同顺序更新冲突
	s.CreateNode(&model.Node{ID: "n1", TemplateID: "t1", Name: "主管", Order: 1})
	s.CreateNode(&model.Node{ID: "n2", TemplateID: "t1", Name: "财务", Order: 2})
	n2, _ := s.GetNode("n2")
	n2.Order = 1
	if err := s.UpdateNode(n2); err != ErrConflict {
		t.Fatalf("node update conflict: got %v", err)
	}
}

func TestUpdateNotFound(t *testing.T) {
	s := newTestStore()
	if err := s.UpdateDepartment(&model.Department{ID: "missing", Name: "x"}); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	if err := s.UpdateApplicant(&model.Applicant{ID: "missing"}); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	if err := s.UpdateTemplate(&model.Template{ID: "missing"}); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	if err := s.UpdateNode(&model.Node{ID: "missing"}); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	if err := s.UpdateRequest(&model.Request{ID: "missing"}); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
}

func TestListBatchesEmptyAndMultiple(t *testing.T) {
	s := newTestStore()
	// 空列表
	if got := s.ListNodesByTemplate("t-none"); len(got) != 0 {
		t.Fatalf("empty nodes by template len = %d", len(got))
	}
	// 多模板节点隔离
	s.CreateNode(&model.Node{ID: "n1", TemplateID: "t1", Name: "主管", Order: 1})
	s.CreateNode(&model.Node{ID: "n2", TemplateID: "t2", Name: "主管", Order: 1})
	if got := s.ListNodesByTemplate("t1"); len(got) != 1 {
		t.Fatalf("nodes by t1 len = %d, want 1", len(got))
	}
}

func TestGetByNameNotFound(t *testing.T) {
	s := newTestStore()
	if _, err := s.GetDepartmentByName("不存在的部门"); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
}

func TestListRequestsEmpty(t *testing.T) {
	s := newTestStore()
	if got := s.ListRequests(); len(got) != 0 {
		t.Fatalf("empty requests len = %d", len(got))
	}
	if got := s.ListRecords(); len(got) != 0 {
		t.Fatalf("empty records len = %d", len(got))
	}
	if got := s.ListTemplates(); len(got) != 0 {
		t.Fatalf("empty templates len = %d", len(got))
	}
}

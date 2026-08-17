package service

import (
	"testing"
	"time"

	"approval/internal/config"
	"approval/internal/model"
	"approval/internal/store"
	"approval/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

// setupFlow 构造基础数据：部门 + 申请人 + 带两个节点的模板。
func setupFlow(t *testing.T) (*Service, *model.Department, *model.Applicant, *model.Template) {
	t.Helper()
	s := newTestService()

	dep, err := s.CreateDepartment(model.Department{Name: "研发部"})
	if err != nil {
		t.Fatalf("create department: %v", err)
	}
	app, err := s.CreateApplicant(model.Applicant{Name: "张三", Email: "zhang@example.com", DepartmentID: dep.ID})
	if err != nil {
		t.Fatalf("create applicant: %v", err)
	}
	tmpl, err := s.CreateTemplate(model.Template{Name: "报销审批"})
	if err != nil {
		t.Fatalf("create template: %v", err)
	}
	if _, err := s.AddNode(tmpl.ID, model.Node{Name: "直属主管", Order: 1}); err != nil {
		t.Fatalf("add node1: %v", err)
	}
	if _, err := s.AddNode(tmpl.ID, model.Node{Name: "财务", Order: 2}); err != nil {
		t.Fatalf("add node2: %v", err)
	}
	return s, dep, app, tmpl
}

func TestDepartmentService(t *testing.T) {
	s := newTestService()
	d1, err := s.CreateDepartment(model.Department{Name: "研发部"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.CreateDepartment(model.Department{Name: "研发部"}); err == nil {
		t.Fatalf("expect conflict on duplicate name")
	}

	items, total, err := s.ListDepartments(1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: %v %d %d", err, total, len(items))
	}

	// 有申请人时不允许删除
	if _, err := s.CreateApplicant(model.Applicant{Name: "张三", Email: "a@x.com", DepartmentID: d1.ID}); err != nil {
		t.Fatalf("create applicant: %v", err)
	}
	if err := s.DeleteDepartment(d1.ID); err == nil {
		t.Fatalf("expect error when department has applicants")
	}
}

func TestApplicantRequiresDepartment(t *testing.T) {
	s := newTestService()
	if _, err := s.CreateApplicant(model.Applicant{Name: "张三", Email: "a@x.com", DepartmentID: "missing"}); err == nil {
		t.Fatalf("expect error when department missing")
	}
}

func TestApplicantDeleteBlockedByPendingRequest(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	req, err := s.CreateRequest(model.Request{Title: "报销", TemplateID: tmpl.ID, ApplicantID: app.ID})
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	if _, err := s.SubmitRequest(req.ID); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if err := s.DeleteApplicant(app.ID); err == nil {
		t.Fatalf("expect error deleting applicant with pending request")
	}
}

func TestTemplateNodesOrder(t *testing.T) {
	s, _, _, tmpl := setupFlow(t)
	nodes, err := s.TemplateNodes(tmpl.ID)
	if err != nil {
		t.Fatalf("template nodes: %v", err)
	}
	if len(nodes) != 2 {
		t.Fatalf("node len = %d, want 2", len(nodes))
	}
	if nodes[0].Order != 1 || nodes[1].Order != 2 {
		t.Fatalf("node order = %d, %d", nodes[0].Order, nodes[1].Order)
	}
}

func TestRequestFullFlow(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)

	req, err := s.CreateRequest(model.Request{Title: "差旅报销", TemplateID: tmpl.ID, ApplicantID: app.ID, Content: "打车费"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if req.Status != model.RequestDraft {
		t.Fatalf("status = %s, want draft", req.Status)
	}

	// 提交 -> pending, 进入第 1 个节点
	req, err = s.SubmitRequest(req.ID)
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if req.Status != model.RequestPending || req.CurrentOrder != 1 {
		t.Fatalf("after submit status=%s order=%d", req.Status, req.CurrentOrder)
	}

	// 第 1 节点通过 -> 流转到第 2 节点
	req, err = s.ApproveRequest(req.ID, "boss", "同意")
	if err != nil {
		t.Fatalf("approve1: %v", err)
	}
	if req.Status != model.RequestPending || req.CurrentOrder != 2 {
		t.Fatalf("after approve1 status=%s order=%d", req.Status, req.CurrentOrder)
	}

	// 第 2 节点通过 -> 整单通过
	req, err = s.ApproveRequest(req.ID, "finance", "同意")
	if err != nil {
		t.Fatalf("approve2: %v", err)
	}
	if req.Status != model.RequestApproved {
		t.Fatalf("final status = %s, want approved", req.Status)
	}
}

func TestRequestReject(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	req, _ := s.CreateRequest(model.Request{Title: "采购", TemplateID: tmpl.ID, ApplicantID: app.ID})
	req, _ = s.SubmitRequest(req.ID)

	req, err := s.RejectRequest(req.ID, "boss", "预算不足")
	if err != nil {
		t.Fatalf("reject: %v", err)
	}
	if req.Status != model.RequestRejected {
		t.Fatalf("status = %s, want rejected", req.Status)
	}
}

func TestRequestInvalidTransitions(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	req, _ := s.CreateRequest(model.Request{Title: "采购", TemplateID: tmpl.ID, ApplicantID: app.ID})
	req, _ = s.SubmitRequest(req.ID)

	// 已提交后再次提交 -> 冲突
	if _, err := s.SubmitRequest(req.ID); err == nil {
		t.Fatalf("expect conflict on re-submit")
	}
	// 已通过后再次通过 -> 冲突
	req, _ = s.ApproveRequest(req.ID, "boss", "")
	req, _ = s.ApproveRequest(req.ID, "finance", "")
	if _, err := s.ApproveRequest(req.ID, "x", ""); err == nil {
		t.Fatalf("expect conflict approving finished request")
	}
}

func TestRequestCancel(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	req, _ := s.CreateRequest(model.Request{Title: "采购", TemplateID: tmpl.ID, ApplicantID: app.ID})
	req, err := s.CancelRequest(req.ID)
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if req.Status != model.RequestCanceled {
		t.Fatalf("status = %s, want canceled", req.Status)
	}
}

func TestCreateRequestWithoutNodes(t *testing.T) {
	s := newTestService()
	dep, _ := s.CreateDepartment(model.Department{Name: "研发部"})
	app, _ := s.CreateApplicant(model.Applicant{Name: "张三", Email: "a@x.com", DepartmentID: dep.ID})
	tmpl, _ := s.CreateTemplate(model.Template{Name: "空模板"})
	if _, err := s.CreateRequest(model.Request{Title: "x", TemplateID: tmpl.ID, ApplicantID: app.ID}); err == nil {
		t.Fatalf("expect error when template has no nodes")
	}
}

func TestBatchOperations(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	var ids []string
	for i := 0; i < 3; i++ {
		req, _ := s.CreateRequest(model.Request{Title: "批量单", TemplateID: tmpl.ID, ApplicantID: app.ID})
		ids = append(ids, req.ID)
	}
	n, err := s.BatchSubmit(ids)
	if err != nil {
		t.Fatalf("batch submit: %v", err)
	}
	if n != 3 {
		t.Fatalf("batch submit success = %d, want 3", n)
	}
	n, _ = s.BatchApprove(ids, "boss")
	if n != 3 {
		t.Fatalf("batch approve success = %d, want 3", n)
	}
}

func TestStats(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	for i := 0; i < 3; i++ {
		req, _ := s.CreateRequest(model.Request{Title: "统计单", TemplateID: tmpl.ID, ApplicantID: app.ID})
		s.SubmitRequest(req.ID)
	}
	stats, err := s.RequestStats()
	if err != nil {
		t.Fatalf("request stats: %v", err)
	}
	if stats.Total != 3 {
		t.Fatalf("total = %d, want 3", stats.Total)
	}
	found := false
	for _, sc := range stats.ByStatus {
		if sc.Status == model.RequestPending && sc.Count == 3 {
			found = true
		}
	}
	if !found {
		t.Fatalf("pending count mismatch: %+v", stats.ByStatus)
	}

	eff, err := s.EfficiencyStats()
	if err != nil {
		t.Fatalf("efficiency stats: %v", err)
	}
	if eff.Pending != 3 {
		t.Fatalf("pending = %d, want 3", eff.Pending)
	}
}

func TestNotificationFlow(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	req, _ := s.CreateRequest(model.Request{Title: "通知测试", TemplateID: tmpl.ID, ApplicantID: app.ID})
	req, _ = s.SubmitRequest(req.ID)

	items, total, err := s.ListNotifications(model.NotificationFilter{RecipientID: app.ID}, 1, 10)
	if err != nil || total != 1 {
		t.Fatalf("list notifications: %v %d", err, total)
	}
	if items[0].Read {
		t.Fatalf("notification should be unread")
	}

	cnt, _ := s.UnreadCount(app.ID)
	if cnt != 1 {
		t.Fatalf("unread = %d, want 1", cnt)
	}

	if _, err := s.MarkNotificationRead(items[0].ID); err != nil {
		t.Fatalf("mark read: %v", err)
	}
	cnt, _ = s.UnreadCount(app.ID)
	if cnt != 0 {
		t.Fatalf("unread after read = %d, want 0", cnt)
	}

	// 催办生成新通知
	if _, err := s.RemindRequest(req.ID); err != nil {
		t.Fatalf("remind: %v", err)
	}
	cnt, _ = s.UnreadCount(app.ID)
	if cnt != 1 {
		t.Fatalf("unread after remind = %d, want 1", cnt)
	}

	// 全部已读
	updated, _ := s.MarkAllRead(app.ID)
	if updated != 1 {
		t.Fatalf("mark all read updated = %d, want 1", updated)
	}
}

func TestListRequestsPagination(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	for i := 0; i < 5; i++ {
		s.CreateRequest(model.Request{Title: "分页单", TemplateID: tmpl.ID, ApplicantID: app.ID})
	}
	items, total, err := s.ListRequests(model.RequestFilter{}, 1, 2)
	if err != nil || total != 5 || len(items) != 2 {
		t.Fatalf("page1: %v total=%d len=%d", err, total, len(items))
	}
	items, total, _ = s.ListRequests(model.RequestFilter{Status: model.RequestDraft}, 1, 10)
	if total != 5 {
		t.Fatalf("draft total = %d, want 5", total)
	}
	_ = items
}

func TestRequestPriorityAndDeadline(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	deadline := time.Now().Add(-time.Hour)
	req, err := s.CreateRequest(model.Request{Title: "加急", TemplateID: tmpl.ID, ApplicantID: app.ID, Priority: model.PriorityUrgent, Deadline: &deadline})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if req.Priority != model.PriorityUrgent {
		t.Fatalf("priority = %s", req.Priority)
	}
	if req.Overdue(time.Now()) != true {
		t.Fatalf("expect overdue")
	}
}

func TestRequestWithdraw(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	req, _ := s.CreateRequest(model.Request{Title: "撤回测试", TemplateID: tmpl.ID, ApplicantID: app.ID})
	req, _ = s.SubmitRequest(req.ID)
	req, err := s.WithdrawRequest(req.ID)
	if err != nil {
		t.Fatalf("withdraw: %v", err)
	}
	if req.Status != model.RequestDraft || req.CurrentOrder != 0 {
		t.Fatalf("after withdraw status=%s order=%d", req.Status, req.CurrentOrder)
	}
	// 再次提交应该成功
	if _, err := s.SubmitRequest(req.ID); err != nil {
		t.Fatalf("re-submit after withdraw: %v", err)
	}
}

func TestRequestTransfer(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	req, _ := s.CreateRequest(model.Request{Title: "转交测试", TemplateID: tmpl.ID, ApplicantID: app.ID})
	req, _ = s.SubmitRequest(req.ID)
	if _, err := s.TransferRequest(req.ID, "boss", "manager", "请代为审批"); err != nil {
		t.Fatalf("transfer: %v", err)
	}
	// 转交后仍是 pending
	req, _ = s.GetRequest(req.ID)
	if req.Status != model.RequestPending {
		t.Fatalf("status after transfer = %s", req.Status)
	}
}

func TestNodeStats(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	req, _ := s.CreateRequest(model.Request{Title: "节点统计", TemplateID: tmpl.ID, ApplicantID: app.ID})
	req, _ = s.SubmitRequest(req.ID)
	s.ApproveRequest(req.ID, "boss", "")
	s.ApproveRequest(req.ID, "finance", "")

	stats, err := s.NodeStats()
	if err != nil {
		t.Fatalf("node stats: %v", err)
	}
	total := 0
	for _, nc := range stats {
		total += nc.Approves
	}
	if total != 2 {
		t.Fatalf("total approves = %d, want 2", total)
	}

	monthly, err := s.MonthlyStats()
	if err != nil || len(monthly) != 1 {
		t.Fatalf("monthly stats: %v len=%d", err, len(monthly))
	}
}

func TestDepartmentStats(t *testing.T) {
	s, dep, _, tmpl := setupFlow(t)
	app2, err := s.CreateApplicant(model.Applicant{Name: "李四", Email: "li@example.com", DepartmentID: dep.ID})
	if err != nil {
		t.Fatalf("create applicant2: %v", err)
	}
	req, _ := s.CreateRequest(model.Request{Title: "部门统计", TemplateID: tmpl.ID, ApplicantID: app2.ID})
	s.SubmitRequest(req.ID)

	stats, err := s.ListDepartmentStats()
	if err != nil {
		t.Fatalf("department stats: %v", err)
	}
	if len(stats) != 1 {
		t.Fatalf("department stats len = %d, want 1", len(stats))
	}
	if stats[0].Applicants != 2 {
		t.Fatalf("applicants = %d, want 2", stats[0].Applicants)
	}
	if stats[0].Requests != 1 {
		t.Fatalf("requests = %d, want 1", stats[0].Requests)
	}
}

func TestListRecordsFilter(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	req, _ := s.CreateRequest(model.Request{Title: "记录筛选", TemplateID: tmpl.ID, ApplicantID: app.ID})
	req, _ = s.SubmitRequest(req.ID)
	s.ApproveRequest(req.ID, "boss", "")
	s.ApproveRequest(req.ID, "finance", "")

	items, total, err := s.ListRecords(model.RecordFilter{RequestID: req.ID}, 1, 10)
	if err != nil || total != 3 || len(items) != 3 {
		t.Fatalf("list records: %v total=%d len=%d", err, total, len(items))
	}
	approveOnly, _, _ := s.ListRecords(model.RecordFilter{RequestID: req.ID, Action: model.RecordActionApprove}, 1, 10)
	if len(approveOnly) != 2 {
		t.Fatalf("approve records = %d, want 2", len(approveOnly))
	}
}

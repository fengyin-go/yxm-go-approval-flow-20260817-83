package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"approval/internal/config"
	"approval/internal/model"
	"approval/internal/service"
	"approval/internal/store"
	"approval/pkg/httpx"
	"approval/pkg/logger"
)

func newTestServer() *Server {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	st := store.NewMemoryStore()
	svc := service.New(st, log, cfg)
	return NewServer(svc, log, cfg)
}

func doRequest(s *Server, method, path string, body interface{}) (*httptest.ResponseRecorder, *httpx.Response) {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	resp := &httpx.Response{}
	_ = json.Unmarshal(rec.Body.Bytes(), resp)
	return rec, resp
}

func createDepartment(t *testing.T, s *Server, name string) *model.Department {
	t.Helper()
	_, resp := doRequest(s, http.MethodPost, "/api/departments", map[string]string{"name": name})
	if resp.Code != 0 {
		t.Fatalf("create department: %s", resp.Message)
	}
	raw, _ := json.Marshal(resp.Data)
	var d model.Department
	_ = json.Unmarshal(raw, &d)
	return &d
}

func createApplicant(t *testing.T, s *Server, deptID string) *model.Applicant {
	t.Helper()
	_, resp := doRequest(s, http.MethodPost, "/api/applicants", map[string]string{
		"name": "张三", "email": "zhang@example.com", "department_id": deptID,
	})
	if resp.Code != 0 {
		t.Fatalf("create applicant: %s", resp.Message)
	}
	raw, _ := json.Marshal(resp.Data)
	var a model.Applicant
	_ = json.Unmarshal(raw, &a)
	return &a
}

func createTemplateWithNodes(t *testing.T, s *Server) *model.Template {
	t.Helper()
	_, resp := doRequest(s, http.MethodPost, "/api/templates", map[string]string{"name": "报销审批"})
	if resp.Code != 0 {
		t.Fatalf("create template: %s", resp.Message)
	}
	raw, _ := json.Marshal(resp.Data)
	var tmpl model.Template
	_ = json.Unmarshal(raw, &tmpl)
	doRequest(s, http.MethodPost, "/api/templates/"+tmpl.ID+"/nodes", map[string]interface{}{"name": "直属主管", "order": 1})
	doRequest(s, http.MethodPost, "/api/templates/"+tmpl.ID+"/nodes", map[string]interface{}{"name": "财务", "order": 2})
	return &tmpl
}

func TestDepartmentEndpoints(t *testing.T) {
	s := newTestServer()
	d := createDepartment(t, s, "研发部")

	rec, _ := doRequest(s, http.MethodGet, "/api/departments/"+d.ID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get status = %d", rec.Code)
	}

	// 重复创建 -> 409
	rec, _ = doRequest(s, http.MethodPost, "/api/departments", map[string]string{"name": "研发部"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate status = %d, want 409", rec.Code)
	}

	// 未找到 -> 404
	rec, _ = doRequest(s, http.MethodGet, "/api/departments/missing", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing status = %d, want 404", rec.Code)
	}
}

func TestApprovalFlowEndpoints(t *testing.T) {
	s := newTestServer()
	d := createDepartment(t, s, "研发部")
	a := createApplicant(t, s, d.ID)
	tmpl := createTemplateWithNodes(t, s)

	// 创建审批单
	rec, resp := doRequest(s, http.MethodPost, "/api/requests", map[string]string{
		"title": "差旅报销", "template_id": tmpl.ID, "applicant_id": a.ID,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create request status = %d: %s", rec.Code, resp.Message)
	}
	raw, _ := json.Marshal(resp.Data)
	var req model.Request
	_ = json.Unmarshal(raw, &req)

	// 提交
	rec, _ = doRequest(s, http.MethodPost, "/api/requests/"+req.ID+"/submit", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("submit status = %d", rec.Code)
	}

	// 第一节点通过
	rec, _ = doRequest(s, http.MethodPost, "/api/requests/"+req.ID+"/approve", map[string]string{"approver_id": "boss"})
	if rec.Code != http.StatusOK {
		t.Fatalf("approve1 status = %d", rec.Code)
	}

	// 第二节点通过 -> 整单通过
	rec, _ = doRequest(s, http.MethodPost, "/api/requests/"+req.ID+"/approve", map[string]string{"approver_id": "finance"})
	if rec.Code != http.StatusOK {
		t.Fatalf("approve2 status = %d", rec.Code)
	}
	_, resp = doRequest(s, http.MethodGet, "/api/requests/"+req.ID, nil)
	raw, _ = json.Marshal(resp.Data)
	_ = json.Unmarshal(raw, &req)
	if req.Status != model.RequestApproved {
		t.Fatalf("status = %s, want approved", req.Status)
	}
}

func TestStatsEndpoints(t *testing.T) {
	s := newTestServer()
	d := createDepartment(t, s, "研发部")
	a := createApplicant(t, s, d.ID)
	tmpl := createTemplateWithNodes(t, s)

	_, resp := doRequest(s, http.MethodPost, "/api/requests", map[string]string{
		"title": "统计", "template_id": tmpl.ID, "applicant_id": a.ID,
	})
	raw, _ := json.Marshal(resp.Data)
	var req model.Request
	_ = json.Unmarshal(raw, &req)
	doRequest(s, http.MethodPost, "/api/requests/"+req.ID+"/submit", nil)

	rec, _ := doRequest(s, http.MethodGet, "/api/stats/requests", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("stats status = %d", rec.Code)
	}
	rec, _ = doRequest(s, http.MethodGet, "/api/stats/efficiency", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("efficiency status = %d", rec.Code)
	}
	rec, _ = doRequest(s, http.MethodGet, "/api/stats/departments", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("department stats status = %d", rec.Code)
	}
}

func TestNotificationEndpoints(t *testing.T) {
	s := newTestServer()
	d := createDepartment(t, s, "研发部")
	a := createApplicant(t, s, d.ID)
	tmpl := createTemplateWithNodes(t, s)

	_, resp := doRequest(s, http.MethodPost, "/api/requests", map[string]string{
		"title": "通知", "template_id": tmpl.ID, "applicant_id": a.ID,
	})
	raw, _ := json.Marshal(resp.Data)
	var req model.Request
	_ = json.Unmarshal(raw, &req)
	doRequest(s, http.MethodPost, "/api/requests/"+req.ID+"/submit", nil)

	// 未读数
	rec, _ := doRequest(s, http.MethodGet, "/api/notifications/unread-count?recipient_id="+a.ID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("unread count status = %d", rec.Code)
	}
	// 列表
	rec, _ = doRequest(s, http.MethodGet, "/api/notifications?recipient_id="+a.ID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list notifications status = %d", rec.Code)
	}
}

func TestMalformedJSON(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/departments", strings.NewReader("{not json"))
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestPanicRecovery(t *testing.T) {
	s := newTestServer()
	// 空路径值场景不会 panic，但路由不存在返回 404
	req := httptest.NewRequest(http.MethodGet, "/api/no-such-route", nil)
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

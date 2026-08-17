package handler

import (
	"net/http"
	"time"

	"approval/internal/model"
	"approval/pkg/httpx"
)

// parseOptionalTime 解析 RFC3339 或 "2006-01-02 15:04:05" 格式的时间；空串返回 nil。
func parseOptionalTime(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return &t, nil
	}
	t, err := time.Parse("2006-01-02 15:04:05", s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *Server) registerRequestRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/requests", s.createRequest)
	mux.HandleFunc("GET /api/requests", s.listRequests)
	mux.HandleFunc("GET /api/requests/{id}", s.getRequest)
	mux.HandleFunc("PUT /api/requests/{id}", s.updateRequest)
	mux.HandleFunc("DELETE /api/requests/{id}", s.deleteRequest)
	mux.HandleFunc("POST /api/requests/{id}/submit", s.submitRequest)
	mux.HandleFunc("POST /api/requests/{id}/approve", s.approveRequest)
	mux.HandleFunc("POST /api/requests/{id}/reject", s.rejectRequest)
	mux.HandleFunc("POST /api/requests/{id}/cancel", s.cancelRequest)
	mux.HandleFunc("POST /api/requests/{id}/withdraw", s.withdrawRequest)
	mux.HandleFunc("POST /api/requests/{id}/transfer", s.transferRequest)
	mux.HandleFunc("POST /api/requests/{id}/remind", s.remindRequest)
	mux.HandleFunc("POST /api/requests/batch-submit", s.batchSubmit)
	mux.HandleFunc("POST /api/requests/batch-approve", s.batchApprove)
	mux.HandleFunc("POST /api/requests/batch-reject", s.batchReject)
}

type requestBody struct {
	Title       string `json:"title"`
	TemplateID  string `json:"template_id"`
	ApplicantID string `json:"applicant_id"`
	Content     string `json:"content"`
	Priority    string `json:"priority"`
	Deadline    string `json:"deadline"`
}

func (s *Server) createRequest(w http.ResponseWriter, r *http.Request) {
	var req requestBody
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	deadline, err := parseOptionalTime(req.Deadline)
	if err != nil {
		httpx.BadRequest(w, "deadline 时间格式非法")
		return
	}
	created, err := s.svc.CreateRequest(model.Request{
		Title: req.Title, TemplateID: req.TemplateID, ApplicantID: req.ApplicantID,
		Content: req.Content, Priority: req.Priority, Deadline: deadline,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, created)
}

func (s *Server) listRequests(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RequestFilter{
		Status:      r.URL.Query().Get("status"),
		TemplateID:  r.URL.Query().Get("template_id"),
		ApplicantID: r.URL.Query().Get("applicant_id"),
		Keyword:     r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListRequests(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRequest(w http.ResponseWriter, r *http.Request) {
	req, err := s.svc.GetRequest(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, req)
}

func (s *Server) updateRequest(w http.ResponseWriter, r *http.Request) {
	var req requestBody
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	deadline, err := parseOptionalTime(req.Deadline)
	if err != nil {
		httpx.BadRequest(w, "deadline 时间格式非法")
		return
	}
	updated, err := s.svc.UpdateRequest(r.PathValue("id"), model.Request{
		Title: req.Title, Content: req.Content, Deadline: deadline, DeadlineSpecified: req.Deadline != "",
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, updated)
}

func (s *Server) deleteRequest(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteRequest(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) submitRequest(w http.ResponseWriter, r *http.Request) {
	req, err := s.svc.SubmitRequest(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, req)
}

type approveRequest struct {
	ApproverID string `json:"approver_id"`
	Comment    string `json:"comment"`
}

func (s *Server) approveRequest(w http.ResponseWriter, r *http.Request) {
	var req approveRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	updated, err := s.svc.ApproveRequest(r.PathValue("id"), req.ApproverID, req.Comment)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, updated)
}

func (s *Server) rejectRequest(w http.ResponseWriter, r *http.Request) {
	var req approveRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	updated, err := s.svc.RejectRequest(r.PathValue("id"), req.ApproverID, req.Comment)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, updated)
}

func (s *Server) cancelRequest(w http.ResponseWriter, r *http.Request) {
	updated, err := s.svc.CancelRequest(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, updated)
}

func (s *Server) remindRequest(w http.ResponseWriter, r *http.Request) {
	updated, err := s.svc.RemindRequest(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, updated)
}

func (s *Server) withdrawRequest(w http.ResponseWriter, r *http.Request) {
	updated, err := s.svc.WithdrawRequest(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, updated)
}

type transferRequest struct {
	FromApproverID string `json:"from_approver_id"`
	ToApproverID   string `json:"to_approver_id"`
	Comment        string `json:"comment"`
}

func (s *Server) transferRequest(w http.ResponseWriter, r *http.Request) {
	var req transferRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	updated, err := s.svc.TransferRequest(r.PathValue("id"), req.FromApproverID, req.ToApproverID, req.Comment)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, updated)
}

type batchRequest struct {
	IDs        []string `json:"ids"`
	ApproverID string   `json:"approver_id"`
}

func (s *Server) batchSubmit(w http.ResponseWriter, r *http.Request) {
	var req batchRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.BatchSubmit(req.IDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"success": n, "total": len(req.IDs)})
}

func (s *Server) batchApprove(w http.ResponseWriter, r *http.Request) {
	var req batchRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.BatchApprove(req.IDs, req.ApproverID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"success": n, "total": len(req.IDs)})
}

func (s *Server) batchReject(w http.ResponseWriter, r *http.Request) {
	var req batchRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.BatchReject(req.IDs, req.ApproverID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"success": n, "total": len(req.IDs)})
}

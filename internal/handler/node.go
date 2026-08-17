package handler

import (
	"net/http"

	"approval/internal/model"
	"approval/pkg/httpx"
)

func (s *Server) registerNodeRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/templates/{id}/nodes", s.addNode)
	mux.HandleFunc("PUT /api/nodes/{id}", s.updateNode)
	mux.HandleFunc("DELETE /api/nodes/{id}", s.deleteNode)
}

type nodeRequest struct {
	Name         string `json:"name"`
	Order        int    `json:"order"`
	ApproverRole string `json:"approver_role"`
}

func (s *Server) addNode(w http.ResponseWriter, r *http.Request) {
	var req nodeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.AddNode(r.PathValue("id"), model.Node{
		Name: req.Name, Order: req.Order, ApproverRole: req.ApproverRole,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, n)
}

func (s *Server) updateNode(w http.ResponseWriter, r *http.Request) {
	var req nodeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.UpdateNode(r.PathValue("id"), model.Node{
		Name: req.Name, Order: req.Order, ApproverRole: req.ApproverRole,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, n)
}

func (s *Server) deleteNode(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteNode(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

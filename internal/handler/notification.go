package handler

import (
	"net/http"

	"approval/internal/model"
	"approval/pkg/httpx"
)

func (s *Server) registerNotificationRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/notifications", s.listNotifications)
	mux.HandleFunc("PUT /api/notifications/{id}/read", s.markNotificationRead)
	mux.HandleFunc("PUT /api/notifications/read-all", s.markAllRead)
	mux.HandleFunc("GET /api/notifications/unread-count", s.unreadCount)
}

func (s *Server) listNotifications(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.NotificationFilter{RecipientID: r.URL.Query().Get("recipient_id")}
	if v := r.URL.Query().Get("read"); v != "" {
		read := v == "true" || v == "1"
		filter.Read = &read
	}
	items, total, err := s.svc.ListNotifications(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) markNotificationRead(w http.ResponseWriter, r *http.Request) {
	n, err := s.svc.MarkNotificationRead(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, n)
}

func (s *Server) markAllRead(w http.ResponseWriter, r *http.Request) {
	count, err := s.svc.MarkAllRead(r.URL.Query().Get("recipient_id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"updated": count})
}

func (s *Server) unreadCount(w http.ResponseWriter, r *http.Request) {
	count, err := s.svc.UnreadCount(r.URL.Query().Get("recipient_id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"unread": count})
}

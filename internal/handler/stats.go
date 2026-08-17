package handler

import (
	"net/http"

	"approval/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/requests", s.requestStats)
	mux.HandleFunc("GET /api/stats/departments", s.departmentStats)
	mux.HandleFunc("GET /api/stats/efficiency", s.efficiencyStats)
	mux.HandleFunc("GET /api/stats/nodes", s.nodeStats)
	mux.HandleFunc("GET /api/stats/monthly", s.monthlyStats)
}

func (s *Server) efficiencyStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.EfficiencyStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) nodeStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.NodeStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) monthlyStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.MonthlyStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) requestStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.RequestStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) departmentStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.ListDepartmentStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

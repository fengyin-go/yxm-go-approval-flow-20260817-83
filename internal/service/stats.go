package service

import (
	"sort"
	"time"

	"approval/internal/model"
)

// StatusCount 状态计数。
type StatusCount struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

// TemplateCount 按模板聚合的审批单数量。
type TemplateCount struct {
	TemplateID   string `json:"template_id"`
	TemplateName string `json:"template_name"`
	Count        int    `json:"count"`
}

// ApplicantCount 按申请人聚合的审批单数量。
type ApplicantCount struct {
	ApplicantID   string `json:"applicant_id"`
	ApplicantName string `json:"applicant_name"`
	Count         int    `json:"count"`
}

// RequestStats 审批单统计报表。
type RequestStats struct {
	Total       int              `json:"total"`
	ByStatus    []StatusCount    `json:"by_status"`
	ByTemplate  []TemplateCount  `json:"by_template"`
	ByApplicant []ApplicantCount `json:"by_applicant"`
}

// RequestStats 计算审批单的多维度统计。
func (s *Service) RequestStats() (*RequestStats, error) {
	requests := s.store.ListRequests()
	stats := &RequestStats{Total: len(requests)}

	statusMap := map[string]int{}
	templateMap := map[string]int{}
	applicantMap := map[string]int{}
	for _, r := range requests {
		statusMap[r.Status]++
		templateMap[r.TemplateID]++
		applicantMap[r.ApplicantID]++
	}

	stats.ByStatus = make([]StatusCount, 0, len(statusMap))
	for st, c := range statusMap {
		stats.ByStatus = append(stats.ByStatus, StatusCount{Status: st, Count: c})
	}
	sort.Slice(stats.ByStatus, func(i, j int) bool { return stats.ByStatus[i].Count > stats.ByStatus[j].Count })

	stats.ByTemplate = make([]TemplateCount, 0, len(templateMap))
	for tid, c := range templateMap {
		name := ""
		if t, err := s.store.GetTemplate(tid); err == nil {
			name = t.Name
		}
		stats.ByTemplate = append(stats.ByTemplate, TemplateCount{TemplateID: tid, TemplateName: name, Count: c})
	}
	sort.Slice(stats.ByTemplate, func(i, j int) bool { return stats.ByTemplate[i].Count > stats.ByTemplate[j].Count })

	stats.ByApplicant = make([]ApplicantCount, 0, len(applicantMap))
	for aid, c := range applicantMap {
		name := ""
		if a, err := s.store.GetApplicant(aid); err == nil {
			name = a.Name
		}
		stats.ByApplicant = append(stats.ByApplicant, ApplicantCount{ApplicantID: aid, ApplicantName: name, Count: c})
	}
	sort.Slice(stats.ByApplicant, func(i, j int) bool { return stats.ByApplicant[i].Count > stats.ByApplicant[j].Count })

	return stats, nil
}

// DepartmentStats 按部门聚合的申请人数量与审批单数量。
type DepartmentStats struct {
	DepartmentID   string `json:"department_id"`
	DepartmentName string `json:"department_name"`
	Applicants     int    `json:"applicants"`
	Requests       int    `json:"requests"`
}

// ListDepartmentStats 返回每个部门的申请人与审批单统计。
func (s *Service) ListDepartmentStats() ([]DepartmentStats, error) {
	departments := s.store.ListDepartments()
	applicants := s.store.ListApplicants()
	requests := s.store.ListRequests()

	result := make([]DepartmentStats, 0, len(departments))
	for _, d := range departments {
		ds := DepartmentStats{DepartmentID: d.ID, DepartmentName: d.Name}
		appSet := map[string]bool{}
		for _, a := range applicants {
			if a.DepartmentID == d.ID {
				appSet[a.ID] = true
			}
		}
		ds.Applicants = len(appSet)
		for _, r := range requests {
			if appSet[r.ApplicantID] {
				ds.Requests++
			}
		}
		result = append(result, ds)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Requests > result[j].Requests })
	return result, nil
}

// PriorityCount 按优先级聚合的数量。
type PriorityCount struct {
	Priority string `json:"priority"`
	Count    int    `json:"count"`
}

// EfficiencyStats 审批效率统计。
type EfficiencyStats struct {
	Total      int             `json:"total"`
	Pending    int             `json:"pending"`
	Overdue    int             `json:"overdue"`
	Approved   int             `json:"approved"`
	Rejected   int             `json:"rejected"`
	AvgHours   float64         `json:"avg_processing_hours"`
	ByPriority []PriorityCount `json:"by_priority"`
}

// EfficiencyStats 计算审批效率指标。
func (s *Service) EfficiencyStats() (*EfficiencyStats, error) {
	requests := s.store.ListRequests()
	now := time.Now()
	stats := &EfficiencyStats{Total: len(requests)}

	priorityMap := map[string]int{}
	var totalHours float64
	var finishedCount int
	for _, r := range requests {
		priorityMap[r.Priority]++
		switch r.Status {
		case model.RequestPending:
			stats.Pending++
			if r.Overdue(now) {
				stats.Overdue++
			}
		case model.RequestApproved:
			stats.Approved++
		case model.RequestRejected:
			stats.Rejected++
		}
		if r.FinishedAt != nil {
			totalHours += r.FinishedAt.Sub(r.CreatedAt).Hours()
			finishedCount++
		}
	}
	if finishedCount > 0 {
		stats.AvgHours = totalHours / float64(finishedCount)
	}

	stats.ByPriority = make([]PriorityCount, 0, len(priorityMap))
	for p, c := range priorityMap {
		stats.ByPriority = append(stats.ByPriority, PriorityCount{Priority: p, Count: c})
	}
	sort.Slice(stats.ByPriority, func(i, j int) bool { return stats.ByPriority[i].Count > stats.ByPriority[j].Count })
	return stats, nil
}

// NodeCount 按审批节点聚合的审批次数。
type NodeCount struct {
	NodeID   string `json:"node_id"`
	NodeName string `json:"node_name"`
	Approves int    `json:"approves"`
}

// NodeStats 统计各审批节点的通过次数（工作量）。
func (s *Service) NodeStats() ([]NodeCount, error) {
	records := s.store.ListRecords()
	countMap := map[string]int{}
	for _, r := range records {
		if r.Action == model.RecordActionApprove && r.NodeID != "" {
			countMap[r.NodeID]++
		}
	}
	result := make([]NodeCount, 0, len(countMap))
	for nid, c := range countMap {
		name := ""
		if n, err := s.store.GetNode(nid); err == nil {
			name = n.Name
		}
		result = append(result, NodeCount{NodeID: nid, NodeName: name, Approves: c})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Approves > result[j].Approves })
	return result, nil
}

// MonthlyCount 按月聚合的审批单数量。
type MonthlyCount struct {
	Month string `json:"month"`
	Count int    `json:"count"`
}

// MonthlyStats 按月统计审批单创建数量。
func (s *Service) MonthlyStats() ([]MonthlyCount, error) {
	requests := s.store.ListRequests()
	countMap := map[string]int{}
	for _, r := range requests {
		key := r.CreatedAt.Format("2006-01")
		countMap[key]++
	}
	result := make([]MonthlyCount, 0, len(countMap))
	for m, c := range countMap {
		result = append(result, MonthlyCount{Month: m, Count: c})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Month > result[j].Month })
	return result, nil
}

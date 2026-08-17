package service

import (
	"sort"

	"approval/internal/model"
)

func (s *Service) GetRecord(id string) (*model.Record, error) {
	return s.store.GetRecord(id)
}

func isAuditAction(action string) bool {
	return action == model.RecordActionSubmit || action == model.RecordActionApprove ||
		action == model.RecordActionReject || action == model.RecordActionTransfer ||
		action == model.RecordActionWithdraw
}

func (s *Service) ListRecords(filter model.RecordFilter, page, size int) ([]*model.Record, int, error) {
	all := s.store.ListRecords()
	matched := make([]*model.Record, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Record{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

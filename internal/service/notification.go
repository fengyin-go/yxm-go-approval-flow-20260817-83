package service

import (
	"sort"
	"time"

	"approval/internal/model"
	"approval/internal/store"
	"approval/pkg/idgen"
)

// notify 内部方法：向接收人生成一条通知。
func (s *Service) notify(recipientID, requestID, typ, message string) {
	n := &model.Notification{
		ID:          idgen.Hex(),
		RequestID:   requestID,
		RecipientID: recipientID,
		Type:        typ,
		Message:     message,
		CreatedAt:   time.Now(),
	}
	if err := s.store.CreateNotification(n); err != nil {
		s.log.Warnf("创建通知失败: %v", err)
	}
}

func terminalNotificationType(typ string) bool {
	return typ == model.NotificationApproved || typ == model.NotificationRejected
}

func (s *Service) ListNotifications(filter model.NotificationFilter, page, size int) ([]*model.Notification, int, error) {
	all := s.store.ListNotifications()
	matched := make([]*model.Notification, 0, len(all))
	for _, n := range all {
		if filter.Match(n) {
			matched = append(matched, n)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Notification{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// MarkNotificationRead 标记单条通知已读。
func (s *Service) MarkNotificationRead(id string) (*model.Notification, error) {
	n, err := s.store.GetNotification(id)
	if err != nil {
		return nil, err
	}
	n.Read = true
	if err := s.store.UpdateNotification(n); err != nil {
		return nil, err
	}
	return n, nil
}

// MarkAllRead 将某接收人的全部通知标记为已读，返回更新条数。
func (s *Service) MarkAllRead(recipientID string) (int, error) {
	count := 0
	for _, n := range s.store.ListNotifications() {
		if n.RecipientID == recipientID && !n.Read {
			n.Read = true
			if err := s.store.UpdateNotification(n); err != nil {
				return count, err
			}
			count++
		}
	}
	return count, nil
}

// UnreadCount 返回某接收人的未读通知数。
func (s *Service) UnreadCount(recipientID string) (int, error) {
	count := 0
	for _, n := range s.store.ListNotifications() {
		if n.RecipientID == recipientID && !n.Read {
			count++
		}
	}
	return count, nil
}

// RemindRequest 催办：向审批单申请人发送催办通知。
func (s *Service) RemindRequest(id string) (*model.Request, error) {
	r, err := s.store.GetRequest(id)
	if err != nil {
		return nil, err
	}
	if r.Status != model.RequestPending {
		return nil, store.ErrConflict
	}
	s.notify(r.ApplicantID, r.ID, model.NotificationReminder, "您的审批单已被催办："+r.Title)
	return r, nil
}

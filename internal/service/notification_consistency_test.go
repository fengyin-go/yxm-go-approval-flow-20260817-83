package service

import (
	"testing"

	"approval/internal/model"
)

func TestRejectedRequestCreatesOnlyRejectedNotification(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	req, _ := s.CreateRequest(model.Request{Title: "notification", TemplateID: tmpl.ID, ApplicantID: app.ID})
	req, err := s.SubmitRequest(req.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.RejectRequest(req.ID, "boss", "no"); err != nil {
		t.Fatal(err)
	}
	var rejected int
	for _, n := range s.store.ListNotifications() {
		if n.RequestID == req.ID && n.Type == model.NotificationRejected {
			rejected++
		}
	}
	if rejected != 1 {
		t.Fatalf("rejected notification count = %d", rejected)
	}
}

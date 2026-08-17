package service

import (
	"testing"

	"approval/internal/model"
)

func TestWithdrawCreatesAnAuditRecord(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	req, _ := s.CreateRequest(model.Request{Title: "withdraw", TemplateID: tmpl.ID, ApplicantID: app.ID})
	req, err := s.SubmitRequest(req.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.WithdrawRequest(req.ID); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, rec := range s.store.ListRecords() {
		if rec.RequestID == req.ID && rec.Action == model.RecordActionWithdraw {
			found = true
		}
	}
	if !found {
		t.Fatal("withdrawal is missing from approval history")
	}
}

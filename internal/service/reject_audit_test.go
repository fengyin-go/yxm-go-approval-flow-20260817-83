package service

import (
	"testing"

	"approval/internal/model"
)

func TestRejectRecordKeepsCurrentNode(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	req, err := s.CreateRequest(model.Request{Title: "audit", TemplateID: tmpl.ID, ApplicantID: app.ID})
	if err != nil {
		t.Fatal(err)
	}
	req, err = s.SubmitRequest(req.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.RejectRequest(req.ID, "boss", "no"); err != nil {
		t.Fatal(err)
	}
	records := s.store.ListRecords()
	var found bool
	for _, rec := range records {
		if rec.Action == model.RecordActionReject {
			found = true
			if rec.NodeID == "" {
				t.Fatal("reject record lost node identity")
			}
		}
	}
	if !found {
		t.Fatal("reject record missing")
	}
}

package service

import (
	"testing"
	"time"

	"approval/internal/model"
)

func TestUpdateRequestCanSetDeadline(t *testing.T) {
	s, _, app, tmpl := setupFlow(t)
	req, err := s.CreateRequest(model.Request{Title: "deadline", TemplateID: tmpl.ID, ApplicantID: app.ID})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Hour)
	updated, err := s.UpdateRequest(req.ID, model.Request{Deadline: &deadline, DeadlineSpecified: true})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Deadline == nil || !updated.Deadline.Equal(deadline) {
		t.Fatalf("deadline was not updated: %+v", updated.Deadline)
	}
}

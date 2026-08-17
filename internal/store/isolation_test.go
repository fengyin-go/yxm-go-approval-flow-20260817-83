package store

import (
	"testing"
	"time"

	"approval/internal/model"
)

func TestRequestReadsAreIsolatedFromStoredState(t *testing.T) {
	s := NewMemoryStore()
	original := &model.Request{ID: "r1", Title: "原始", Status: model.RequestDraft, CreatedAt: time.Now()}
	if err := s.CreateRequest(original); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetRequest(original.ID)
	if err != nil {
		t.Fatal(err)
	}
	got.Status = model.RequestApproved
	got.Title = "被篡改"
	again, err := s.GetRequest(original.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Status != model.RequestDraft || again.Title != "原始" {
		t.Fatalf("stored request changed through read result: %+v", again)
	}
}

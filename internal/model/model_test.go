package model

import (
	"testing"
	"time"
)

func TestDepartmentValidate(t *testing.T) {
	if err := (&Department{Name: "研发部"}).Validate(); err != nil {
		t.Fatalf("valid department: %v", err)
	}
	if err := (&Department{Name: "  "}).Validate(); err == nil {
		t.Fatalf("expect error for empty name")
	}
}

func TestApplicantValidate(t *testing.T) {
	a := &Applicant{Name: "张三", Email: "zhang@example.com", DepartmentID: "d1"}
	if err := a.Validate(); err != nil {
		t.Fatalf("valid applicant: %v", err)
	}
	a.Email = ""
	if err := a.Validate(); err == nil {
		t.Fatalf("expect error for empty email")
	}
}

func TestApplicantFilter(t *testing.T) {
	a := &Applicant{Name: "张三", Email: "zhang@example.com", DepartmentID: "d1"}
	if !(ApplicantFilter{DepartmentID: "d1"}).Match(a) {
		t.Fatalf("expect match by department")
	}
	if (ApplicantFilter{DepartmentID: "d2"}).Match(a) {
		t.Fatalf("expect no match by department")
	}
	if !(ApplicantFilter{Keyword: "张"}).Match(a) {
		t.Fatalf("expect match by keyword")
	}
	if (ApplicantFilter{Keyword: "李"}).Match(a) {
		t.Fatalf("expect no match by keyword")
	}
}

func TestTemplateValidate(t *testing.T) {
	if err := (&Template{Name: "报销审批"}).Validate(); err != nil {
		t.Fatalf("valid template: %v", err)
	}
	if err := (&Template{}).Validate(); err == nil {
		t.Fatalf("expect error for empty name")
	}
}

func TestNodeValidate(t *testing.T) {
	n := &Node{TemplateID: "t1", Name: "主管", Order: 1}
	if err := n.Validate(); err != nil {
		t.Fatalf("valid node: %v", err)
	}
	n.Order = 0
	if err := n.Validate(); err == nil {
		t.Fatalf("expect error for order < 1")
	}
}

func TestRequestValidate(t *testing.T) {
	r := &Request{Title: "采购", TemplateID: "t1", ApplicantID: "a1"}
	if err := r.Validate(); err != nil {
		t.Fatalf("valid request: %v", err)
	}
	if r.Status != RequestDraft {
		t.Fatalf("default status = %s, want draft", r.Status)
	}
	if r.Priority != PriorityNormal {
		t.Fatalf("default priority = %s, want normal", r.Priority)
	}
	r.Priority = "invalid"
	if err := r.Validate(); err == nil {
		t.Fatalf("expect error for invalid priority")
	}
}

func TestRequestTransitions(t *testing.T) {
	cases := []struct {
		from, to string
		want     bool
	}{
		{RequestDraft, RequestPending, true},
		{RequestDraft, RequestRejected, true},
		{RequestDraft, RequestCanceled, true},
		{RequestPending, RequestApproved, true},
		{RequestPending, RequestRejected, true},
		{RequestPending, RequestDraft, true},
		{RequestApproved, RequestPending, false},
		{RequestRejected, RequestDraft, false},
		{RequestCanceled, RequestPending, false},
	}
	for _, c := range cases {
		if got := CanTransitionRequest(c.from, c.to); got != c.want {
			t.Fatalf("transition %s->%s = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestIsTerminalRequest(t *testing.T) {
	for _, s := range []string{RequestApproved, RequestRejected, RequestCanceled} {
		if !IsTerminalRequest(s) {
			t.Fatalf("%s should be terminal", s)
		}
	}
	for _, s := range []string{RequestDraft, RequestPending} {
		if IsTerminalRequest(s) {
			t.Fatalf("%s should not be terminal", s)
		}
	}
}

func TestRequestOverdue(t *testing.T) {
	deadline := time.Now().Add(-time.Hour)
	r := &Request{Deadline: &deadline}
	if !r.Overdue(time.Now()) {
		t.Fatalf("expect overdue")
	}
	noDeadline := &Request{}
	if noDeadline.Overdue(time.Now()) {
		t.Fatalf("expect not overdue without deadline")
	}
}

func TestRequestFilter(t *testing.T) {
	r := &Request{Title: "采购电脑", Status: RequestPending, TemplateID: "t1", ApplicantID: "a1"}
	if !(RequestFilter{Status: RequestPending}).Match(r) {
		t.Fatalf("expect match by status")
	}
	if (RequestFilter{Status: RequestDraft}).Match(r) {
		t.Fatalf("expect no match by status")
	}
	if !(RequestFilter{Keyword: "采购"}).Match(r) {
		t.Fatalf("expect match by keyword")
	}
}

func TestRecordValidate(t *testing.T) {
	rec := &Record{RequestID: "r1"}
	if err := rec.Validate(); err != nil {
		t.Fatalf("valid record: %v", err)
	}
	if rec.Action != RecordActionSubmit {
		t.Fatalf("default action = %s", rec.Action)
	}
	rec.Action = "invalid"
	if err := rec.Validate(); err == nil {
		t.Fatalf("expect error for invalid action")
	}
}

func TestRecordFilter(t *testing.T) {
	rec := &Record{RequestID: "r1", ApproverID: "boss", Action: RecordActionApprove}
	if !(RecordFilter{Action: RecordActionApprove}).Match(rec) {
		t.Fatalf("expect match by action")
	}
	if (RecordFilter{Action: RecordActionReject}).Match(rec) {
		t.Fatalf("expect no match by action")
	}
}

func TestNotificationValidate(t *testing.T) {
	n := &Notification{RecipientID: "a1", Type: NotificationSubmitted}
	if err := n.Validate(); err != nil {
		t.Fatalf("valid notification: %v", err)
	}
	n.RecipientID = ""
	if err := n.Validate(); err == nil {
		t.Fatalf("expect error for empty recipient")
	}
}

func TestNotificationFilter(t *testing.T) {
	read := true
	n := &Notification{RecipientID: "a1", Read: true}
	if !(NotificationFilter{Read: &read}).Match(n) {
		t.Fatalf("expect match read=true")
	}
	unread := false
	if (NotificationFilter{Read: &unread}).Match(n) {
		t.Fatalf("expect no match read=false")
	}
}

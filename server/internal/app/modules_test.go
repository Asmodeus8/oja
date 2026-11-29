package app

import (
	"context"
	"testing"
	"time"

	"github.com/Asmodeus8/oja/server/internal/seed"
)

func TestProjectsDeskPeople(t *testing.T) {
	pool, h := setup(t)
	if err := seed.Demo(context.Background(), pool, h); err != nil {
		t.Fatal(err)
	}
	owner, orgID := login(t, h, seed.DemoEmail, seed.DemoPassword)
	member, _ := login(t, h, "amaka@oja.dev", seed.DemoPassword)
	base := "/api/orgs/" + orgID

	_, list := owner.call("GET", base+"/projects/", nil)
	projects := list["items"].([]any)
	if len(projects) != 4 {
		t.Fatalf("want 4 demo projects, got %d", len(projects))
	}
	pid := projects[0].(map[string]any)["id"].(string)
	code, task := owner.call("POST", base+"/projects/tasks", map[string]any{"project_id": pid, "title": "Test task"})
	if code != 201 || task["status"] != "todo" {
		t.Fatalf("create task %d %v", code, task)
	}
	code, task = owner.call("PATCH", base+"/projects/tasks/"+task["id"].(string), map[string]any{"status": "done"})
	if code != 200 || task["completed_at"] == nil {
		t.Fatalf("complete task %d %v", code, task)
	}
	code, task = owner.call("PATCH", base+"/projects/tasks/"+task["id"].(string), map[string]any{"status": "in_progress"})
	if code != 200 || task["completed_at"] != nil {
		t.Fatalf("reopen task %d %v", code, task)
	}
	if code, _ := owner.call("POST", base+"/projects/time", map[string]any{"project_id": pid, "minutes": 2000}); code != 422 {
		t.Fatalf("over-long time entry accepted: %d", code)
	}

	code, tk := owner.call("POST", base+"/desk/tickets", map[string]any{"subject": "Outage", "description": "No power", "priority": "urgent"})
	if code != 201 || tk["number"] == nil || tk["first_responded_at"] != nil {
		t.Fatalf("create ticket %d %v", code, tk)
	}
	created, _ := time.Parse(time.RFC3339Nano, tk["created_at"].(string))
	due, _ := time.Parse(time.RFC3339Nano, tk["first_response_due"].(string))
	if d := due.Sub(created); d < 59*time.Minute || d > 61*time.Minute {
		t.Fatalf("urgent first-response SLA should be 1h, got %v", d)
	}
	id := tk["id"].(string)
	_, tk = owner.call("POST", base+"/desk/tickets/"+id+"/messages", map[string]any{"kind": "note", "body": "internal"})
	if tk["first_responded_at"] != nil || tk["status"] != "open" {
		t.Fatalf("a note must not count as a response %v", tk)
	}
	_, tk = owner.call("POST", base+"/desk/tickets/"+id+"/messages", map[string]any{"kind": "reply", "body": "On it"})
	if tk["first_responded_at"] == nil || tk["status"] != "pending" {
		t.Fatalf("reply should set first response and pending %v", tk)
	}
	_, tk = owner.call("POST", base+"/desk/tickets/"+id+"/messages", map[string]any{"kind": "customer", "body": "Still down"})
	if tk["status"] != "open" {
		t.Fatalf("customer message should reopen %v", tk)
	}

	_, staff := member.call("GET", base+"/people/employees", nil)
	for _, e := range staff["items"].([]any) {
		if e.(map[string]any)["monthly_salary"] != nil {
			t.Fatal("member can see salaries")
		}
	}
	_, staff = owner.call("GET", base+"/people/employees", nil)
	if staff["items"].([]any)[0].(map[string]any)["monthly_salary"] == nil {
		t.Fatal("owner can't see salaries")
	}
	if code, _ := member.call("POST", base+"/people/employees", map[string]any{"first_name": "X", "start_date": "2026-01-01"}); code != 403 {
		t.Fatalf("member created employee: %d", code)
	}
	next := time.Now().AddDate(0, 2, 0)
	for next.Weekday() != time.Monday {
		next = next.AddDate(0, 0, 1)
	}
	code, leave := member.call("POST", base+"/people/leave", map[string]any{"type": "annual", "start_date": next.Format(time.DateOnly), "end_date": next.AddDate(0, 0, 1).Format(time.DateOnly)})
	if code != 201 || leave["days"].(float64) != 2 || leave["status"] != "pending" {
		t.Fatalf("request leave %d %v", code, leave)
	}
	if code, _ := member.call("POST", base+"/people/leave", map[string]any{"type": "sick", "start_date": next.AddDate(0, 0, 1).Format(time.DateOnly), "end_date": next.AddDate(0, 0, 1).Format(time.DateOnly)}); code != 409 {
		t.Fatalf("overlapping leave accepted: %d", code)
	}
	if code, _ := member.call("POST", base+"/people/leave/"+leave["id"].(string)+"/approve", nil); code != 403 {
		t.Fatalf("member approved leave: %d", code)
	}
	if code, l := owner.call("POST", base+"/people/leave/"+leave["id"].(string)+"/approve", nil); code != 200 || l["status"] != "approved" {
		t.Fatalf("owner approve %d %v", code, l)
	}
	if code, _ := member.call("POST", base+"/people/leave", map[string]any{"type": "annual", "start_date": next.AddDate(0, 1, 0).Format(time.DateOnly), "end_date": next.AddDate(0, 3, 0).Format(time.DateOnly)}); code != 422 {
		t.Fatalf("leave over allowance accepted: %d", code)
	}
	code, day := member.call("GET", base+"/people/attendance/today", nil)
	if code != 200 || day["linked"] != true {
		t.Fatalf("my day %d %v", code, day)
	}
}

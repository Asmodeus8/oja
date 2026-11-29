package seed

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type teamMember struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
}

func demoProjects(c *client, now time.Time, owners, companies, deals []string) error {
	projects := []struct {
		name, desc, status string
		company, deal      int
		startDays, dueDays int
		budget             int64
		tasks              []struct {
			title, status, priority string
			due                     int
			minutes                 int
		}
	}{
		{"Island Smile UPS upgrade", "Replace the dental suite UPS with a 10kVA online unit and lithium storage.", "completed", 5, 7, -40, -8, 2_750_000, []struct {
			title, status, priority string
			due                     int
			minutes                 int
		}{
			{"Survey electrical panel", "done", "high", -35, 180},
			{"Order UPS and batteries", "done", "medium", -30, 45},
			{"Install and commission", "done", "high", -12, 600},
			{"Train practice staff", "done", "low", -9, 90},
		}},
		{"Ajah Fresh 10kVA hybrid", "Hybrid inverter, 20 panels and 15kWh storage for the store and cold display.", "active", 3, 8, -20, 10, 8_300_000, []struct {
			title, status, priority string
			due                     int
			minutes                 int
		}{
			{"Roof structural check", "done", "high", -15, 150},
			{"Mount panel rails", "done", "medium", -6, 480},
			{"Run DC cabling to inverter room", "in_progress", "high", 2, 300},
			{"Install inverter and batteries", "todo", "urgent", 5, 0},
			{"Commission and hand over", "todo", "medium", 10, 0},
			{"Set up remote monitoring", "review", "low", 4, 60},
		}},
		{"Ikeja Medicare backup power", "20kVA backup for theatre and pharmacy fridges.", "active", 1, 0, -5, 30, 18_500_000, []struct {
			title, status, priority string
			due                     int
			minutes                 int
		}{
			{"Critical load list with matron", "done", "urgent", -2, 120},
			{"Single-line diagram", "in_progress", "high", 3, 240},
			{"Changeover switch spec", "todo", "high", 6, 0},
			{"Procurement plan", "todo", "medium", 12, 0},
			{"Confirm generator runtime logs", "todo", "high", -3, 0},
		}},
		{"Ogba cold room feasibility", "Energy audit and options report for the cold rooms.", "on_hold", 6, 2, -10, 25, 450_000, []struct {
			title, status, priority string
			due                     int
			minutes                 int
		}{
			{"Collect 30 days of meter readings", "in_progress", "medium", 7, 90},
			{"Draft options report", "todo", "medium", 20, 0},
		}},
	}
	for pi, p := range projects {
		var proj idOnly
		if err := c.do("POST", "/projects/", map[string]any{
			"name": p.name, "description": p.desc, "status": p.status, "company_id": companies[p.company], "deal_id": deals[p.deal],
			"owner_id": owners[pi%len(owners)], "start_date": day(now.AddDate(0, 0, p.startDays)), "due_date": day(now.AddDate(0, 0, p.dueDays)),
			"budget": naira(p.budget),
		}, &proj); err != nil {
			return err
		}
		for ti, t := range p.tasks {
			var task idOnly
			if err := c.do("POST", "/projects/tasks", map[string]any{
				"project_id": proj.ID, "title": t.title, "status": t.status, "priority": t.priority, "assignee_id": owners[(pi+ti)%len(owners)],
				"due_date": day(now.AddDate(0, 0, t.due)),
			}, &task); err != nil {
				return err
			}
			if t.minutes > 0 {
				if err := c.do("POST", "/projects/time", map[string]any{
					"project_id": proj.ID, "task_id": task.ID, "minutes": t.minutes, "date": day(now.AddDate(0, 0, min(t.due, 0)-1)), "note": "Site work",
				}, nil); err != nil {
					return err
				}
			}
			if ti == 0 {
				if err := c.do("POST", "/projects/tasks/"+task.ID+"/comments", map[string]any{"body": "Photos are in the shared drive. Client signed off the plan."}, nil); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func demoDesk(ctx context.Context, pool *pgxpool.Pool, c *client, owners, companies, contacts []string) error {
	tickets := []struct {
		subject, body, priority, channel string
		company                          int
		assign                           int
		replies                          []string
		note                             string
		status                           string
		ageHours                         int
	}{
		{"Inverter beeping at night", "Our inverter beeps every few minutes after 11pm and the display shows E04. Please help.", "high", "whatsapp", 3, 3,
			[]string{"Thanks Segun. E04 is a battery low-voltage warning. We'll check the battery settings remotely now."}, "Battery cut-off set to 44V, should be 48V.", "resolved", 30},
		{"Request for maintenance visit", "We'd like the quarterly maintenance visit moved to next Tuesday.", "low", "email", 5, 2,
			[]string{"Done, Tuesday 10am is booked for you."}, "", "closed", 80},
		{"Panels not charging after storm", "Since the storm on Sunday the batteries stay at 40% even at noon.", "urgent", "phone", 0, 3,
			nil, "Possible blown DC fuse. Bayo to visit.", "open", 3},
		{"Invoice copy needed", "Please send a copy of last month's invoice for our auditors.", "medium", "email", 4, 0, nil, "", "open", 10},
		{"Monitoring app login", "I can't log in to the monitoring app, it says my account is locked.", "medium", "web", 2, 1,
			[]string{"We've unlocked it. Please reset your password from the link we just sent."}, "", "pending", 20},
		{"Quote for extra panels", "Can we add 6 more panels to the existing system?", "low", "email", 8, -1, nil, "", "open", 50},
	}
	for _, t := range tickets {
		body := map[string]any{"subject": t.subject, "description": t.body, "priority": t.priority, "channel": t.channel,
			"company_id": companies[t.company], "contact_id": contacts[t.company]}
		if t.assign >= 0 {
			body["assignee_id"] = owners[t.assign%len(owners)]
		}
		var tk idOnly
		if err := c.do("POST", "/desk/tickets", body, &tk); err != nil {
			return err
		}
		if t.note != "" {
			if err := c.do("POST", "/desk/tickets/"+tk.ID+"/messages", map[string]any{"kind": "note", "body": t.note}, nil); err != nil {
				return err
			}
		}
		for _, r := range t.replies {
			if err := c.do("POST", "/desk/tickets/"+tk.ID+"/messages", map[string]any{"kind": "reply", "body": r}, nil); err != nil {
				return err
			}
		}
		if t.status == "resolved" || t.status == "closed" {
			if err := c.do("PATCH", "/desk/tickets/"+tk.ID, map[string]any{"status": t.status}, nil); err != nil {
				return err
			}
		}
		if err := backdate(ctx, pool, tk.ID, time.Duration(t.ageHours)*time.Hour); err != nil {
			return err
		}
	}
	return nil
}

func backdate(ctx context.Context, pool *pgxpool.Pool, ticketID string, age time.Duration) error {
	if _, err := pool.Exec(ctx, `with ordered as (
		select id, row_number() over (order by created_at) - 1 as n from ticket_messages where ticket_id = $1)
		update ticket_messages m set created_at = now() - $2::interval + o.n * interval '47 minutes' from ordered o where m.id = o.id`, ticketID, fmt.Sprintf("%d hours", int(age.Hours()))); err != nil {
		return err
	}
	_, err := pool.Exec(ctx, `update tickets t set
		first_response_due = t.first_response_due - $2::interval,
		resolution_due = t.resolution_due - $2::interval,
		created_at = now() - $2::interval,
		first_responded_at = (select min(created_at) from ticket_messages where ticket_id = t.id and kind = 'reply'),
		resolved_at = case when t.resolved_at is not null then (select max(created_at) from ticket_messages where ticket_id = t.id) + interval '20 minutes' end,
		updated_at = now() - $2::interval / 2
		where t.id = $1`, ticketID, fmt.Sprintf("%d hours", int(age.Hours())))
	return err
}

func demoPeople(ctx context.Context, pool *pgxpool.Pool, c *client, orgID string, now time.Time, team []teamMember) error {
	byEmail := map[string]string{}
	for _, m := range team {
		byEmail[m.Email] = m.UserID
	}
	staff := []struct {
		first, last, email, title, dept, typ string
		salary                               int64
		years                                int
		manager                              int
	}{
		{"Tolu", "Adeyemi", DemoEmail, "Managing Director", "Management", "full_time", 1_200_000, 4, -1},
		{"Chidi", "Okeke", "chidi@oja.dev", "Operations Manager", "Operations", "full_time", 750_000, 3, 0},
		{"Amaka", "Nwosu", "amaka@oja.dev", "Accountant", "Finance", "full_time", 520_000, 2, 0},
		{"Bayo", "Lawal", "bayo@oja.dev", "Lead Technician", "Field Engineering", "full_time", 480_000, 3, 1},
		{"Ifeoma", "Chukwu", "ifeoma@adeyemisolar.example", "Sales Executive", "Sales", "full_time", 350_000, 1, 0},
		{"Musa", "Abdullahi", "musa@adeyemisolar.example", "Solar Technician", "Field Engineering", "full_time", 280_000, 2, 3},
		{"Femi", "Oladipo", "femi@adeyemisolar.example", "Solar Technician", "Field Engineering", "contract", 250_000, 1, 3},
		{"Grace", "Etim", "grace@adeyemisolar.example", "Customer Support Officer", "Operations", "full_time", 220_000, 1, 1},
		{"Kelechi", "Uzo", "kelechi@adeyemisolar.example", "Engineering Intern", "Field Engineering", "intern", 80_000, 0, 3},
	}
	ids := make([]string, len(staff))
	for i, p := range staff {
		start := now.AddDate(-p.years, -(i % 5), -(i * 3))
		body := map[string]any{"first_name": p.first, "last_name": p.last, "email": p.email, "job_title": p.title, "department": p.dept,
			"employment_type": p.typ, "monthly_salary": naira(p.salary), "start_date": day(start), "phone": "+234 70" + string(rune('1'+i)) + " 555 0100"}
		if uid, ok := byEmail[p.email]; ok {
			body["user_id"] = uid
		}
		if p.manager >= 0 {
			body["manager_id"] = ids[p.manager]
		}
		var e idOnly
		if err := c.do("POST", "/people/employees", body, &e); err != nil {
			return err
		}
		ids[i] = e.ID
	}
	monday := now.AddDate(0, 0, -int(now.Weekday()+6)%7)
	leaves := []struct {
		emp          int
		typ          string
		start, end   int
		reason, then string
	}{
		{5, "annual", 14, 18, "Family wedding in Kano", ""},
		{6, "sick", -1, 1, "Malaria, doctor's note attached", "approve"},
		{4, "annual", -30, -26, "Holiday", "approve"},
		{7, "annual", 21, 22, "Personal errands", ""},
		{2, "annual", 35, 39, "Christmas travel", "approve"},
		{8, "other", 7, 7, "Exam at university", "reject"},
	}
	for _, l := range leaves {
		var req idOnly
		if err := c.do("POST", "/people/leave", map[string]any{"employee_id": ids[l.emp], "type": l.typ,
			"start_date": day(monday.AddDate(0, 0, l.start)), "end_date": day(monday.AddDate(0, 0, l.end)), "reason": l.reason}, &req); err != nil {
			return err
		}
		if l.then != "" {
			if err := c.do("POST", "/people/leave/"+req.ID+"/"+l.then, nil, nil); err != nil {
				return err
			}
		}
	}
	for i, id := range ids {
		if i == 6 {
			continue
		}
		in := time.Date(now.Year(), now.Month(), now.Day(), 7, 40+i*3, 0, 0, time.UTC)
		if in.After(now) {
			continue
		}
		var out any
		if i%3 == 0 && in.Add(9*time.Hour).Before(now) {
			out = in.Add(9 * time.Hour)
		}
		if _, err := pool.Exec(ctx, `insert into attendance(org_id, employee_id, date, check_in, check_out) values($1,$2,current_date,$3,$4)`, orgID, id, in, out); err != nil {
			return err
		}
	}
	return nil
}

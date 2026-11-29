package people

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Asmodeus8/oja/server/internal/audit"
	"github.com/Asmodeus8/oja/server/internal/db"
	"github.com/Asmodeus8/oja/server/internal/httpx"
	"github.com/Asmodeus8/oja/server/internal/org"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

func WorkingDays(start, end time.Time) int {
	if end.Before(start) {
		return 0
	}
	n := 0
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
			n++
		}
	}
	return n
}

type Leave struct {
	ID           string     `json:"id"`
	EmployeeID   string     `json:"employee_id"`
	EmployeeName string     `json:"employee_name"`
	Department   string     `json:"department"`
	Type         string     `json:"type"`
	StartDate    httpx.Date `json:"start_date"`
	EndDate      httpx.Date `json:"end_date"`
	Days         int        `json:"days"`
	Reason       string     `json:"reason"`
	Status       string     `json:"status"`
	DecidedBy    *string    `json:"decided_by_name"`
	DecidedAt    *time.Time `json:"decided_at"`
	Created      time.Time  `json:"created_at"`
}

const leaveSelect = `select l.id, l.employee_id, trim(e.first_name || ' ' || e.last_name), e.department, l.type, l.start_date, l.end_date, l.days, l.reason,
	l.status, u.name, l.decided_at, l.created_at, count(*) over()
	from leave_requests l join employees e on e.id = l.employee_id left join users u on u.id = l.decided_by`

func scanLeave(row pgx.CollectableRow, total *int) (Leave, error) {
	var l Leave
	var start, end time.Time
	err := row.Scan(&l.ID, &l.EmployeeID, &l.EmployeeName, &l.Department, &l.Type, &start, &end, &l.Days, &l.Reason, &l.Status, &l.DecidedBy, &l.DecidedAt, &l.Created, total)
	l.StartDate, l.EndDate = httpx.Date{Time: start}, httpx.Date{Time: end}
	return l, err
}

func (s *Service) ListLeave(w http.ResponseWriter, r *http.Request) error {
	pg := httpx.ParsePage(r)
	q := r.URL.Query()
	employee := q.Get("employee_id")
	if q.Get("mine") == "true" {
		id, err := s.myEmployee(r.Context(), s.Pool)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.OK(w, httpx.List[Leave]{Items: []Leave{}})
		}
		if err != nil {
			return err
		}
		employee = id
	}
	rows, err := s.Pool.Query(r.Context(), leaveSelect+` where l.org_id = $1 and ($2 = '' or l.status = $2) and ($3 = '' or l.employee_id::text = $3)
		and ($4 = '' or ($4 = 'upcoming' and l.end_date >= current_date))
		order by case l.status when 'pending' then 0 else 1 end, l.start_date desc limit $5 offset $6`,
		org.FromContext(r.Context()).OrgID, q.Get("status"), employee, q.Get("when"), pg.Limit, pg.Offset)
	if err != nil {
		return err
	}
	total := 0
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Leave, error) { return scanLeave(row, &total) })
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Leave]{Items: items, Total: total})
}

var leaveTypes = map[string]bool{"annual": true, "sick": true, "unpaid": true, "maternity": true, "paternity": true, "other": true}

func (s *Service) RequestLeave(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		EmployeeID string      `json:"employee_id"`
		Type       string      `json:"type"`
		StartDate  *httpx.Date `json:"start_date"`
		EndDate    *httpx.Date `json:"end_date"`
		Reason     string      `json:"reason"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	actor := org.Actor(ctx)
	isAdmin := org.FromContext(ctx).Role.AtLeast(org.Admin)
	if in.EmployeeID == "" {
		id, err := s.myEmployee(ctx, s.Pool)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.Invalid(map[string]string{"employee_id": "Your login isn't linked to an employee record yet"})
		}
		if err != nil {
			return err
		}
		in.EmployeeID = id
	} else if !isAdmin {
		mine, err := s.myEmployee(ctx, s.Pool)
		if err != nil || mine != in.EmployeeID {
			return httpx.Forbidden()
		}
	}
	v := httpx.V{}
	v.Check(leaveTypes[in.Type], "type", "Choose a leave type")
	v.Check(in.StartDate != nil && !in.StartDate.IsZero(), "start_date", "Pick a start date")
	v.Check(in.EndDate != nil && !in.EndDate.IsZero(), "end_date", "Pick an end date")
	if err := v.Err(); err != nil {
		return err
	}
	days := WorkingDays(in.StartDate.Time, in.EndDate.Time)
	v.Check(!in.EndDate.Before(in.StartDate.Time), "end_date", "End date can't be before the start")
	v.Check(days > 0, "end_date", "Pick at least one working day")
	if err := v.Err(); err != nil {
		return err
	}
	var id string
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var name string
		var allowance int
		if err := tx.QueryRow(ctx, `select first_name, annual_leave_days from employees where org_id = $1 and id::text = $2 and status = 'active' for update`,
			actor.OrgID, in.EmployeeID).Scan(&name, &allowance); err != nil {
			return err
		}
		var overlap bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from leave_requests where employee_id::text = $1 and status in ('pending','approved')
			and daterange(start_date, end_date, '[]') && daterange($2::date, $3::date, '[]'))`, in.EmployeeID, in.StartDate.Time, in.EndDate.Time).Scan(&overlap); err != nil {
			return err
		}
		if overlap {
			return httpx.Conflict("These dates overlap another leave request")
		}
		if in.Type == "annual" {
			var used int
			if err := tx.QueryRow(ctx, `select coalesce(sum(days), 0) from leave_requests where employee_id::text = $1 and type = 'annual'
				and status in ('pending','approved') and date_part('year', start_date) = date_part('year', $2::date)`, in.EmployeeID, in.StartDate.Time).Scan(&used); err != nil {
				return err
			}
			if used+days > allowance {
				return httpx.Invalid(map[string]string{"end_date": "That's more annual leave than is left this year"})
			}
		}
		if err := tx.QueryRow(ctx, `insert into leave_requests(org_id, employee_id, type, start_date, end_date, days, reason) values($1,$2,$3,$4,$5,$6,$7) returning id`,
			actor.OrgID, in.EmployeeID, in.Type, in.StartDate.Time, in.EndDate.Time, days, strings.TrimSpace(in.Reason)).Scan(&id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, actor, "create", "leave", id, "Leave requested for "+name)
	})
	if err != nil {
		return err
	}
	rows, err := s.Pool.Query(ctx, leaveSelect+` where l.id = $1`, id)
	if err != nil {
		return err
	}
	total := 0
	l, err := pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Leave, error) { return scanLeave(row, &total) })
	if err != nil {
		return err
	}
	return httpx.Created(w, l)
}

func (s *Service) DecideLeave(w http.ResponseWriter, r *http.Request) error {
	action := chi.URLParam(r, "action")
	next := map[string]string{"approve": "approved", "reject": "rejected", "cancel": "cancelled"}[action]
	if next == "" {
		return httpx.NotFound()
	}
	ctx := r.Context()
	actor := org.Actor(ctx)
	isAdmin := org.FromContext(ctx).Role.AtLeast(org.Admin)
	if next != "cancelled" && !isAdmin {
		return httpx.Forbidden()
	}
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var status, employeeID string
		var userID *string
		if err := tx.QueryRow(ctx, `select l.status, l.employee_id, e.user_id::text from leave_requests l join employees e on e.id = l.employee_id
			where l.org_id = $1 and l.id::text = $2 for update of l`, actor.OrgID, id).Scan(&status, &employeeID, &userID); err != nil {
			return err
		}
		if next == "cancelled" && !isAdmin && (userID == nil || *userID != actor.UserID) {
			return httpx.Forbidden()
		}
		if userID != nil && *userID == actor.UserID && next == "approved" {
			return httpx.Conflict("Someone else needs to approve your own leave")
		}
		if status != "pending" && !(next == "cancelled" && status == "approved") {
			return httpx.Conflict("This request has already been decided")
		}
		if _, err := tx.Exec(ctx, `update leave_requests set status = $2, decided_by = $3, decided_at = now() where id::text = $1`, id, next, actor.UserID); err != nil {
			return err
		}
		return audit.Record(ctx, tx, actor, action, "leave", id, "Leave "+next)
	})
	if err != nil {
		return err
	}
	rows, err := s.Pool.Query(ctx, leaveSelect+` where l.id::text = $1`, id)
	if err != nil {
		return err
	}
	total := 0
	l, err := pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Leave, error) { return scanLeave(row, &total) })
	if err != nil {
		return err
	}
	return httpx.OK(w, l)
}

type Balance struct {
	EmployeeID   string `json:"employee_id"`
	EmployeeName string `json:"employee_name"`
	Allowance    int    `json:"allowance"`
	Used         int    `json:"used"`
	Pending      int    `json:"pending"`
	Remaining    int    `json:"remaining"`
}

func (s *Service) Balances(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.Pool.Query(r.Context(), `select e.id, trim(e.first_name || ' ' || e.last_name), e.annual_leave_days,
		coalesce(sum(l.days) filter (where l.status = 'approved'), 0), coalesce(sum(l.days) filter (where l.status = 'pending'), 0)
		from employees e left join leave_requests l on l.employee_id = e.id and l.type = 'annual' and date_part('year', l.start_date) = date_part('year', current_date)
		where e.org_id = $1 and e.status = 'active' and ($2 = '' or e.id::text = $2) group by e.id order by e.first_name`,
		org.FromContext(r.Context()).OrgID, r.URL.Query().Get("employee_id"))
	if err != nil {
		return err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Balance, error) {
		var b Balance
		err := row.Scan(&b.EmployeeID, &b.EmployeeName, &b.Allowance, &b.Used, &b.Pending)
		b.Remaining = b.Allowance - b.Used - b.Pending
		return b, err
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Balance]{Items: items, Total: len(items)})
}

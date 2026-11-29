package people

import (
	"context"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/Asmodeus8/oja/server/internal/audit"
	"github.com/Asmodeus8/oja/server/internal/db"
	"github.com/Asmodeus8/oja/server/internal/httpx"
	"github.com/Asmodeus8/oja/server/internal/org"
	"github.com/Asmodeus8/oja/server/internal/ref"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	Pool *pgxpool.Pool
}

type Employee struct {
	ID             string     `json:"id"`
	UserID         *string    `json:"user_id"`
	FirstName      string     `json:"first_name"`
	LastName       string     `json:"last_name"`
	Email          string     `json:"email"`
	Phone          string     `json:"phone"`
	JobTitle       string     `json:"job_title"`
	Department     string     `json:"department"`
	EmploymentType string     `json:"employment_type"`
	Status         string     `json:"status"`
	ManagerID      *string    `json:"manager_id"`
	ManagerName    *string    `json:"manager_name"`
	StartDate      httpx.Date `json:"start_date"`
	MonthlySalary  *int64     `json:"monthly_salary"`
	AnnualLeave    int        `json:"annual_leave_days"`
	OnLeaveToday   bool       `json:"on_leave_today"`
	Created        time.Time  `json:"created_at"`
}

const employeeSelect = `select e.id, e.user_id, e.first_name, e.last_name, e.email, e.phone, e.job_title, e.department, e.employment_type, e.status,
	e.manager_id, nullif(trim(m.first_name || ' ' || m.last_name), ''), e.start_date, e.monthly_salary, e.annual_leave_days,
	exists(select 1 from leave_requests l where l.employee_id = e.id and l.status = 'approved' and current_date between l.start_date and l.end_date),
	e.created_at, count(*) over()
	from employees e left join employees m on m.id = e.manager_id`

func scanEmployee(row pgx.CollectableRow, total *int, showPay bool) (Employee, error) {
	var e Employee
	var start time.Time
	var salary int64
	err := row.Scan(&e.ID, &e.UserID, &e.FirstName, &e.LastName, &e.Email, &e.Phone, &e.JobTitle, &e.Department, &e.EmploymentType, &e.Status,
		&e.ManagerID, &e.ManagerName, &start, &salary, &e.AnnualLeave, &e.OnLeaveToday, &e.Created, total)
	e.StartDate = httpx.Date{Time: start}
	if showPay {
		e.MonthlySalary = &salary
	}
	return e, err
}

func canSeePay(r *http.Request) bool { return org.FromContext(r.Context()).Role.AtLeast(org.Admin) }

func (s *Service) List(w http.ResponseWriter, r *http.Request) error {
	pg := httpx.ParsePage(r)
	q := r.URL.Query()
	if q.Get("limit") == "" {
		pg.Limit = 200
	}
	status := q.Get("status")
	if status == "" {
		status = "active"
	}
	pay := canSeePay(r)
	rows, err := s.Pool.Query(r.Context(), employeeSelect+` where e.org_id = $1 and ($2 = 'all' or e.status = $2) and ($3 = '' or e.department = $3)
		and ($4 = '' or (e.first_name || ' ' || e.last_name) ilike '%'||$4||'%' or e.job_title ilike '%'||$4||'%' or e.email ilike '%'||$4||'%')
		order by e.department, e.first_name limit $5 offset $6`, org.FromContext(r.Context()).OrgID, status, q.Get("department"), pg.Q, pg.Limit, pg.Offset)
	if err != nil {
		return err
	}
	total := 0
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Employee, error) { return scanEmployee(row, &total, pay) })
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Employee]{Items: items, Total: total})
}

func (s *Service) get(r *http.Request, id string) (Employee, error) {
	rows, err := s.Pool.Query(r.Context(), employeeSelect+` where e.org_id = $1 and e.id::text = $2`, org.FromContext(r.Context()).OrgID, id)
	if err != nil {
		return Employee{}, err
	}
	total := 0
	pay := canSeePay(r)
	return pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Employee, error) { return scanEmployee(row, &total, pay) })
}

func (s *Service) Get(w http.ResponseWriter, r *http.Request) error {
	e, err := s.get(r, chi.URLParam(r, "id"))
	if err != nil {
		return err
	}
	return httpx.OK(w, e)
}

type employeeInput struct {
	UserID         *string     `json:"user_id"`
	FirstName      *string     `json:"first_name"`
	LastName       *string     `json:"last_name"`
	Email          *string     `json:"email"`
	Phone          *string     `json:"phone"`
	JobTitle       *string     `json:"job_title"`
	Department     *string     `json:"department"`
	EmploymentType *string     `json:"employment_type"`
	Status         *string     `json:"status"`
	ManagerID      *string     `json:"manager_id"`
	StartDate      *httpx.Date `json:"start_date"`
	MonthlySalary  *int64      `json:"monthly_salary"`
	AnnualLeave    *int        `json:"annual_leave_days"`
}

var employmentTypes = map[string]bool{"full_time": true, "part_time": true, "contract": true, "intern": true}

func (s *Service) validate(r *http.Request, in *employeeInput, creating bool, selfID string) error {
	v := httpx.V{}
	if creating || in.FirstName != nil {
		v.Require("first_name", ref.Trim(&in.FirstName), "Enter a first name")
	}
	if creating {
		v.Check(in.StartDate != nil && !in.StartDate.IsZero(), "start_date", "Enter a start date")
	}
	if in.Email != nil && strings.TrimSpace(*in.Email) != "" {
		e := strings.ToLower(strings.TrimSpace(*in.Email))
		in.Email = &e
		_, err := mail.ParseAddress(e)
		v.Check(err == nil, "email", "Enter a valid email")
	}
	if in.EmploymentType != nil {
		v.Check(employmentTypes[*in.EmploymentType], "employment_type", "Choose a valid type")
	}
	if in.Status != nil {
		v.Check(*in.Status == "active" || *in.Status == "exited", "status", "Choose active or exited")
	}
	if in.MonthlySalary != nil {
		v.Check(*in.MonthlySalary >= 0, "monthly_salary", "Salary can't be negative")
	}
	if in.AnnualLeave != nil {
		v.Check(*in.AnnualLeave >= 0 && *in.AnnualLeave <= 365, "annual_leave_days", "Use 0 to 365 days")
	}
	if in.ManagerID != nil && selfID != "" {
		v.Check(*in.ManagerID != selfID, "manager_id", "Someone can't manage themselves")
	}
	ctx := r.Context()
	orgID := org.FromContext(ctx).OrgID
	if err := ref.Check(ctx, s.Pool, orgID, v, "manager_id", "employee", in.ManagerID); err != nil {
		return err
	}
	if err := ref.Check(ctx, s.Pool, orgID, v, "user_id", "user", in.UserID); err != nil {
		return err
	}
	return v.Err()
}

func dateArg(d *httpx.Date) any {
	if d == nil || d.IsZero() {
		return nil
	}
	return d.Time
}

func (s *Service) Create(w http.ResponseWriter, r *http.Request) error {
	var in employeeInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := s.validate(r, &in, true, ""); err != nil {
		return err
	}
	ctx := r.Context()
	actor := org.Actor(ctx)
	var id string
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `insert into employees(org_id, user_id, first_name, last_name, email, phone, job_title, department, employment_type, manager_id,
			start_date, monthly_salary, annual_leave_days) values($1,$2,$3,coalesce($4,''),coalesce($5,''),coalesce($6,''),coalesce($7,''),coalesce($8,''),
			coalesce($9,'full_time'),$10,$11,coalesce($12::bigint,0),coalesce($13::int,20)) returning id`,
			actor.OrgID, ref.Null(in.UserID), *in.FirstName, in.LastName, in.Email, in.Phone, in.JobTitle, in.Department, in.EmploymentType,
			ref.Null(in.ManagerID), dateArg(in.StartDate), in.MonthlySalary, in.AnnualLeave).Scan(&id)
		if db.IsUnique(err) {
			return httpx.Invalid(map[string]string{"user_id": "This login already has an employee record"})
		}
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, actor, "create", "employee", id, "Added employee "+*in.FirstName)
	})
	if err != nil {
		return err
	}
	e, err := s.get(r, id)
	if err != nil {
		return err
	}
	return httpx.Created(w, e)
}

func (s *Service) Update(w http.ResponseWriter, r *http.Request) error {
	var in employeeInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	id := chi.URLParam(r, "id")
	if err := s.validate(r, &in, false, id); err != nil {
		return err
	}
	ctx := r.Context()
	actor := org.Actor(ctx)
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update employees set user_id = case when $3::boolean then $4::uuid else user_id end,
			first_name = coalesce($5, first_name), last_name = coalesce($6, last_name), email = coalesce($7, email), phone = coalesce($8, phone),
			job_title = coalesce($9, job_title), department = coalesce($10, department), employment_type = coalesce($11, employment_type),
			status = coalesce($12, status), manager_id = case when $13::boolean then $14::uuid else manager_id end,
			start_date = coalesce($15::date, start_date), monthly_salary = coalesce($16::bigint, monthly_salary),
			annual_leave_days = coalesce($17::int, annual_leave_days), updated_at = now() where org_id = $1 and id::text = $2`,
			actor.OrgID, id, in.UserID != nil, ref.Null(in.UserID), in.FirstName, in.LastName, in.Email, in.Phone, in.JobTitle, in.Department,
			in.EmploymentType, in.Status, in.ManagerID != nil, ref.Null(in.ManagerID), dateArg(in.StartDate), in.MonthlySalary, in.AnnualLeave)
		if db.IsUnique(err) {
			return httpx.Invalid(map[string]string{"user_id": "This login already has an employee record"})
		}
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound()
		}
		return audit.Record(ctx, tx, actor, "update", "employee", id, "Updated employee record")
	})
	if err != nil {
		return err
	}
	return s.Get(w, r)
}

func (s *Service) myEmployee(ctx context.Context, q db.Q) (string, error) {
	actor := org.Actor(ctx)
	var id string
	err := q.QueryRow(ctx, `select id from employees where org_id = $1 and user_id = $2 and status = 'active'`, actor.OrgID, actor.UserID).Scan(&id)
	return id, err
}

func (s *Service) Me(w http.ResponseWriter, r *http.Request) error {
	id, err := s.myEmployee(r.Context(), s.Pool)
	if err != nil {
		return err
	}
	e, err := s.get(r, id)
	if err != nil {
		return err
	}
	e.MonthlySalary = nil
	return httpx.OK(w, e)
}

func (s *Service) Departments(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.Pool.Query(r.Context(), `select department, count(*) from employees where org_id = $1 and status = 'active' and department <> ''
		group by department order by department`, org.FromContext(r.Context()).OrgID)
	if err != nil {
		return err
	}
	type dept struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (dept, error) {
		var d dept
		return d, row.Scan(&d.Name, &d.Count)
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[dept]{Items: items, Total: len(items)})
}

type Summary struct {
	Headcount      int64  `json:"headcount"`
	OnLeaveToday   int64  `json:"on_leave_today"`
	PendingLeave   int64  `json:"pending_leave"`
	CheckedInToday int64  `json:"checked_in_today"`
	JoinedThisYear int64  `json:"joined_this_year"`
	MonthlyPayroll *int64 `json:"monthly_payroll"`
	Departments    int64  `json:"departments"`
}

func (s *Service) Summary(w http.ResponseWriter, r *http.Request) error {
	var out Summary
	var payroll int64
	err := s.Pool.QueryRow(r.Context(), `select
		(select count(*) from employees where org_id = $1 and status = 'active'),
		(select count(distinct employee_id) from leave_requests where org_id = $1 and status = 'approved' and current_date between start_date and end_date),
		(select count(*) from leave_requests where org_id = $1 and status = 'pending'),
		(select count(*) from attendance where org_id = $1 and date = current_date),
		(select count(*) from employees where org_id = $1 and start_date >= date_trunc('year', current_date)),
		(select coalesce(sum(monthly_salary), 0) from employees where org_id = $1 and status = 'active'),
		(select count(distinct department) from employees where org_id = $1 and status = 'active' and department <> '')`, org.FromContext(r.Context()).OrgID).
		Scan(&out.Headcount, &out.OnLeaveToday, &out.PendingLeave, &out.CheckedInToday, &out.JoinedThisYear, &payroll, &out.Departments)
	if err != nil {
		return err
	}
	if canSeePay(r) {
		out.MonthlyPayroll = &payroll
	}
	return httpx.OK(w, out)
}

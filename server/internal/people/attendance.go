package people

import (
	"errors"
	"net/http"
	"time"

	"github.com/Asmodeus8/oja/server/internal/audit"
	"github.com/Asmodeus8/oja/server/internal/db"
	"github.com/Asmodeus8/oja/server/internal/httpx"
	"github.com/Asmodeus8/oja/server/internal/org"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type AttendanceRow struct {
	EmployeeID   string     `json:"employee_id"`
	EmployeeName string     `json:"employee_name"`
	Department   string     `json:"department"`
	Date         httpx.Date `json:"date"`
	CheckIn      *time.Time `json:"check_in"`
	CheckOut     *time.Time `json:"check_out"`
	OnLeave      bool       `json:"on_leave"`
	Minutes      int        `json:"minutes"`
}

func (s *Service) Attendance(w http.ResponseWriter, r *http.Request) error {
	date, err := httpx.QueryDate(r, "date", time.Now())
	if err != nil {
		return err
	}
	rows, err := s.Pool.Query(r.Context(), `select e.id, trim(e.first_name || ' ' || e.last_name), e.department, a.check_in, a.check_out,
		exists(select 1 from leave_requests l where l.employee_id = e.id and l.status = 'approved' and $2::date between l.start_date and l.end_date)
		from employees e left join attendance a on a.employee_id = e.id and a.date = $2::date
		where e.org_id = $1 and e.status = 'active' and e.start_date <= $2::date order by e.department, e.first_name`, org.FromContext(r.Context()).OrgID, date)
	if err != nil {
		return err
	}
	now := time.Now()
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (AttendanceRow, error) {
		var a AttendanceRow
		err := row.Scan(&a.EmployeeID, &a.EmployeeName, &a.Department, &a.CheckIn, &a.CheckOut, &a.OnLeave)
		a.Date = httpx.Date{Time: date}
		if a.CheckIn != nil {
			end := now
			if a.CheckOut != nil {
				end = *a.CheckOut
			}
			a.Minutes = int(end.Sub(*a.CheckIn).Minutes())
		}
		return a, err
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[AttendanceRow]{Items: items, Total: len(items)})
}

func (s *Service) Clock(w http.ResponseWriter, r *http.Request) error {
	action := chi.URLParam(r, "action")
	if action != "in" && action != "out" {
		return httpx.NotFound()
	}
	ctx := r.Context()
	actor := org.Actor(ctx)
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		empID, err := s.myEmployee(ctx, tx)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.Conflict("Your login isn't linked to an employee record yet")
		}
		if err != nil {
			return err
		}
		if action == "in" {
			_, err := tx.Exec(ctx, `insert into attendance(org_id, employee_id, date, check_in) values($1,$2,current_date,now())`, actor.OrgID, empID)
			if db.IsUnique(err) {
				return httpx.Conflict("You've already checked in today")
			}
			if err != nil {
				return err
			}
			return audit.Record(ctx, tx, actor, "check_in", "attendance", empID, "Checked in")
		}
		tag, err := tx.Exec(ctx, `update attendance set check_out = now() where employee_id = $1 and date = current_date and check_out is null`, empID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("Check in first")
		}
		return audit.Record(ctx, tx, actor, "check_out", "attendance", empID, "Checked out")
	})
	if err != nil {
		return err
	}
	return s.MyDay(w, r)
}

func (s *Service) MyDay(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	empID, err := s.myEmployee(ctx, s.Pool)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.OK(w, map[string]any{"linked": false})
	}
	if err != nil {
		return err
	}
	var in, out *time.Time
	err = s.Pool.QueryRow(ctx, `select check_in, check_out from attendance where employee_id = $1 and date = current_date`, empID).Scan(&in, &out)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	return httpx.OK(w, map[string]any{"linked": true, "employee_id": empID, "check_in": in, "check_out": out})
}

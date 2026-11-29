package projects

import (
	"net/http"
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

type Project struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Status      string      `json:"status"`
	CompanyID   *string     `json:"company_id"`
	CompanyName *string     `json:"company_name"`
	DealID      *string     `json:"deal_id"`
	OwnerID     *string     `json:"owner_id"`
	OwnerName   *string     `json:"owner_name"`
	StartDate   *httpx.Date `json:"start_date"`
	DueDate     *httpx.Date `json:"due_date"`
	Budget      int64       `json:"budget"`
	TasksTotal  int         `json:"tasks_total"`
	TasksDone   int         `json:"tasks_done"`
	Overdue     int         `json:"tasks_overdue"`
	Minutes     int64       `json:"minutes_logged"`
	Created     time.Time   `json:"created_at"`
	Updated     time.Time   `json:"updated_at"`
}

const projectSelect = `select p.id, p.name, p.description, p.status, p.company_id, co.name, p.deal_id, p.owner_id, u.name, p.start_date, p.due_date, p.budget,
	(select count(*) from tasks t where t.project_id = p.id),
	(select count(*) from tasks t where t.project_id = p.id and t.status = 'done'),
	(select count(*) from tasks t where t.project_id = p.id and t.status <> 'done' and t.due_date < current_date),
	(select coalesce(sum(minutes), 0) from time_entries e where e.project_id = p.id),
	p.created_at, p.updated_at, count(*) over()
	from projects p left join companies co on co.id = p.company_id left join users u on u.id = p.owner_id`

func dateP(t *time.Time) *httpx.Date {
	if t == nil {
		return nil
	}
	return &httpx.Date{Time: *t}
}

func scanProject(row pgx.CollectableRow, total *int) (Project, error) {
	var p Project
	var start, due *time.Time
	err := row.Scan(&p.ID, &p.Name, &p.Description, &p.Status, &p.CompanyID, &p.CompanyName, &p.DealID, &p.OwnerID, &p.OwnerName, &start, &due, &p.Budget,
		&p.TasksTotal, &p.TasksDone, &p.Overdue, &p.Minutes, &p.Created, &p.Updated, total)
	p.StartDate, p.DueDate = dateP(start), dateP(due)
	return p, err
}

func (s *Service) List(w http.ResponseWriter, r *http.Request) error {
	pg := httpx.ParsePage(r)
	q := r.URL.Query()
	rows, err := s.Pool.Query(r.Context(), projectSelect+` where p.org_id = $1 and ($2 = '' or p.name ilike '%'||$2||'%' or co.name ilike '%'||$2||'%')
		and (($3 = '' and p.status <> 'archived') or p.status = $3) and ($4 = '' or p.company_id::text = $4)
		order by case p.status when 'active' then 0 when 'on_hold' then 1 when 'completed' then 2 else 3 end, p.due_date nulls last, p.created_at desc
		limit $5 offset $6`, org.FromContext(r.Context()).OrgID, pg.Q, q.Get("status"), q.Get("company_id"), pg.Limit, pg.Offset)
	if err != nil {
		return err
	}
	total := 0
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Project, error) { return scanProject(row, &total) })
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Project]{Items: items, Total: total})
}

func (s *Service) get(r *http.Request, id string) (Project, error) {
	rows, err := s.Pool.Query(r.Context(), projectSelect+` where p.org_id = $1 and p.id::text = $2`, org.FromContext(r.Context()).OrgID, id)
	if err != nil {
		return Project{}, err
	}
	total := 0
	return pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Project, error) { return scanProject(row, &total) })
}

func (s *Service) Get(w http.ResponseWriter, r *http.Request) error {
	p, err := s.get(r, chi.URLParam(r, "id"))
	if err != nil {
		return err
	}
	return httpx.OK(w, p)
}

type projectInput struct {
	Name        *string     `json:"name"`
	Description *string     `json:"description"`
	Status      *string     `json:"status"`
	CompanyID   *string     `json:"company_id"`
	DealID      *string     `json:"deal_id"`
	OwnerID     *string     `json:"owner_id"`
	StartDate   *httpx.Date `json:"start_date"`
	DueDate     *httpx.Date `json:"due_date"`
	Budget      *int64      `json:"budget"`
}

var statuses = map[string]bool{"active": true, "on_hold": true, "completed": true, "archived": true}

func dateArg(d *httpx.Date) any {
	if d == nil || d.IsZero() {
		return nil
	}
	return d.Time
}

func (s *Service) validate(r *http.Request, in *projectInput, creating bool) error {
	v := httpx.V{}
	if creating || in.Name != nil {
		v.Require("name", ref.Trim(&in.Name), "Name the project")
	}
	if in.Status != nil {
		v.Check(statuses[*in.Status], "status", "Choose a valid status")
	}
	if in.Budget != nil {
		v.Check(*in.Budget >= 0, "budget", "Budget can't be negative")
	}
	if in.StartDate != nil && in.DueDate != nil && !in.StartDate.IsZero() && !in.DueDate.IsZero() {
		v.Check(!in.DueDate.Before(in.StartDate.Time), "due_date", "Due date can't be before the start")
	}
	ctx := r.Context()
	orgID := org.FromContext(ctx).OrgID
	for _, c := range []struct {
		field, kind string
		id          *string
	}{{"company_id", "company", in.CompanyID}, {"deal_id", "deal", in.DealID}, {"owner_id", "user", in.OwnerID}} {
		if err := ref.Check(ctx, s.Pool, orgID, v, c.field, c.kind, c.id); err != nil {
			return err
		}
	}
	return v.Err()
}

func (s *Service) Create(w http.ResponseWriter, r *http.Request) error {
	var in projectInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.OwnerID == nil {
		me := org.Actor(r.Context()).UserID
		in.OwnerID = &me
	}
	if err := s.validate(r, &in, true); err != nil {
		return err
	}
	ctx := r.Context()
	var id string
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `insert into projects(org_id, name, description, status, company_id, deal_id, owner_id, start_date, due_date, budget)
			values($1,$2,coalesce($3,''),coalesce($4,'active'),$5,$6,$7,$8,$9,coalesce($10::bigint,0)) returning id`,
			org.FromContext(ctx).OrgID, *in.Name, in.Description, in.Status, ref.Null(in.CompanyID), ref.Null(in.DealID), ref.Null(in.OwnerID),
			dateArg(in.StartDate), dateArg(in.DueDate), in.Budget).Scan(&id)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "create", "project", id, "Created project "+*in.Name)
	})
	if err != nil {
		return err
	}
	p, err := s.get(r, id)
	if err != nil {
		return err
	}
	return httpx.Created(w, p)
}

func (s *Service) Update(w http.ResponseWriter, r *http.Request) error {
	var in projectInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := s.validate(r, &in, false); err != nil {
		return err
	}
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update projects set name = coalesce($3, name), description = coalesce($4, description), status = coalesce($5, status),
			company_id = case when $6::boolean then $7::uuid else company_id end,
			deal_id = case when $8::boolean then $9::uuid else deal_id end,
			owner_id = case when $10::boolean then $11::uuid else owner_id end,
			start_date = case when $12::boolean then $13::date else start_date end,
			due_date = case when $14::boolean then $15::date else due_date end,
			budget = coalesce($16::bigint, budget), updated_at = now() where org_id = $1 and id::text = $2`,
			org.FromContext(ctx).OrgID, id, in.Name, in.Description, in.Status, in.CompanyID != nil, ref.Null(in.CompanyID), in.DealID != nil, ref.Null(in.DealID),
			in.OwnerID != nil, ref.Null(in.OwnerID), in.StartDate != nil, dateArg(in.StartDate), in.DueDate != nil, dateArg(in.DueDate), in.Budget)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound()
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "update", "project", id, "Updated project")
	})
	if err != nil {
		return err
	}
	return s.Get(w, r)
}

func (s *Service) Delete(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var name string
		if err := tx.QueryRow(ctx, `delete from projects where org_id = $1 and id::text = $2 returning name`, org.FromContext(ctx).OrgID, id).Scan(&name); err != nil {
			return err
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "delete", "project", id, "Deleted project "+name)
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

type Summary struct {
	Active       int64 `json:"active_projects"`
	MyOpenTasks  int64 `json:"my_open_tasks"`
	MyOverdue    int64 `json:"my_overdue_tasks"`
	DueThisWeek  int64 `json:"tasks_due_this_week"`
	MinutesWeek  int64 `json:"minutes_logged_this_week"`
	CompletedWek int64 `json:"tasks_completed_this_week"`
}

func (s *Service) Summary(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	orgID := org.FromContext(ctx).OrgID
	me := org.Actor(ctx).UserID
	var out Summary
	err := s.Pool.QueryRow(ctx, `select
		(select count(*) from projects where org_id = $1 and status = 'active'),
		(select count(*) from tasks where org_id = $1 and assignee_id = $2 and status <> 'done'),
		(select count(*) from tasks where org_id = $1 and assignee_id = $2 and status <> 'done' and due_date < current_date),
		(select count(*) from tasks where org_id = $1 and status <> 'done' and due_date between current_date and current_date + 7),
		(select coalesce(sum(minutes), 0) from time_entries where org_id = $1 and date > current_date - 7),
		(select count(*) from tasks where org_id = $1 and completed_at > now() - interval '7 days')`, orgID, me).
		Scan(&out.Active, &out.MyOpenTasks, &out.MyOverdue, &out.DueThisWeek, &out.MinutesWeek, &out.CompletedWek)
	if err != nil {
		return err
	}
	return httpx.OK(w, out)
}

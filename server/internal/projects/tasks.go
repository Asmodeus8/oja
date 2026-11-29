package projects

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Asmodeus8/oja/server/internal/audit"
	"github.com/Asmodeus8/oja/server/internal/db"
	"github.com/Asmodeus8/oja/server/internal/httpx"
	"github.com/Asmodeus8/oja/server/internal/org"
	"github.com/Asmodeus8/oja/server/internal/ref"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type Task struct {
	ID           string      `json:"id"`
	ProjectID    string      `json:"project_id"`
	ProjectName  string      `json:"project_name"`
	Title        string      `json:"title"`
	Description  string      `json:"description"`
	Status       string      `json:"status"`
	Priority     string      `json:"priority"`
	AssigneeID   *string     `json:"assignee_id"`
	AssigneeName *string     `json:"assignee_name"`
	DueDate      *httpx.Date `json:"due_date"`
	Position     float64     `json:"position"`
	CompletedAt  *time.Time  `json:"completed_at"`
	Comments     int         `json:"comments"`
	Minutes      int64       `json:"minutes_logged"`
	Created      time.Time   `json:"created_at"`
	Updated      time.Time   `json:"updated_at"`
}

const taskSelect = `select t.id, t.project_id, p.name, t.title, t.description, t.status, t.priority, t.assignee_id, u.name, t.due_date, t.position, t.completed_at,
	(select count(*) from task_comments c where c.task_id = t.id), (select coalesce(sum(minutes), 0) from time_entries e where e.task_id = t.id),
	t.created_at, t.updated_at, count(*) over()
	from tasks t join projects p on p.id = t.project_id left join users u on u.id = t.assignee_id`

func scanTask(row pgx.CollectableRow, total *int) (Task, error) {
	var t Task
	var due *time.Time
	err := row.Scan(&t.ID, &t.ProjectID, &t.ProjectName, &t.Title, &t.Description, &t.Status, &t.Priority, &t.AssigneeID, &t.AssigneeName, &due,
		&t.Position, &t.CompletedAt, &t.Comments, &t.Minutes, &t.Created, &t.Updated, total)
	t.DueDate = dateP(due)
	return t, err
}

func (s *Service) ListTasks(w http.ResponseWriter, r *http.Request) error {
	pg := httpx.ParsePage(r)
	q := r.URL.Query()
	if q.Get("limit") == "" {
		pg.Limit = 200
	}
	assignee := q.Get("assignee_id")
	if q.Get("mine") == "true" {
		assignee = org.Actor(r.Context()).UserID
	}
	open := q.Get("open") == "true"
	rows, err := s.Pool.Query(r.Context(), taskSelect+` where t.org_id = $1 and ($2 = '' or t.project_id::text = $2) and ($3 = '' or t.assignee_id::text = $3)
		and ($4 = '' or t.status = $4) and (not $5 or t.status <> 'done') and ($6 = '' or t.title ilike '%'||$6||'%')
		order by case t.status when 'todo' then 0 when 'in_progress' then 1 when 'review' then 2 else 3 end, t.position, t.created_at
		limit $7 offset $8`, org.FromContext(r.Context()).OrgID, q.Get("project_id"), assignee, q.Get("status"), open, pg.Q, pg.Limit, pg.Offset)
	if err != nil {
		return err
	}
	total := 0
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Task, error) { return scanTask(row, &total) })
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Task]{Items: items, Total: total})
}

func (s *Service) getTask(r *http.Request, id string) (Task, error) {
	rows, err := s.Pool.Query(r.Context(), taskSelect+` where t.org_id = $1 and t.id::text = $2`, org.FromContext(r.Context()).OrgID, id)
	if err != nil {
		return Task{}, err
	}
	total := 0
	return pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Task, error) { return scanTask(row, &total) })
}

func (s *Service) GetTask(w http.ResponseWriter, r *http.Request) error {
	t, err := s.getTask(r, chi.URLParam(r, "id"))
	if err != nil {
		return err
	}
	return httpx.OK(w, t)
}

type taskInput struct {
	ProjectID   *string     `json:"project_id"`
	Title       *string     `json:"title"`
	Description *string     `json:"description"`
	Status      *string     `json:"status"`
	Priority    *string     `json:"priority"`
	AssigneeID  *string     `json:"assignee_id"`
	DueDate     *httpx.Date `json:"due_date"`
	Position    *float64    `json:"position"`
}

var taskStatuses = map[string]bool{"todo": true, "in_progress": true, "review": true, "done": true}
var priorities = map[string]bool{"low": true, "medium": true, "high": true, "urgent": true}

func (s *Service) validateTask(r *http.Request, in *taskInput, creating bool) error {
	v := httpx.V{}
	if creating || in.Title != nil {
		v.Require("title", ref.Trim(&in.Title), "Give the task a title")
	}
	if creating {
		v.Check(in.ProjectID != nil && *in.ProjectID != "", "project_id", "Pick a project")
	}
	if in.Status != nil {
		v.Check(taskStatuses[*in.Status], "status", "Choose a valid status")
	}
	if in.Priority != nil {
		v.Check(priorities[*in.Priority], "priority", "Choose a valid priority")
	}
	ctx := r.Context()
	orgID := org.FromContext(ctx).OrgID
	if err := ref.Check(ctx, s.Pool, orgID, v, "project_id", "project", in.ProjectID); err != nil {
		return err
	}
	if err := ref.Check(ctx, s.Pool, orgID, v, "assignee_id", "user", in.AssigneeID); err != nil {
		return err
	}
	return v.Err()
}

func (s *Service) CreateTask(w http.ResponseWriter, r *http.Request) error {
	var in taskInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := s.validateTask(r, &in, true); err != nil {
		return err
	}
	ctx := r.Context()
	actor := org.Actor(ctx)
	var id string
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `insert into tasks(org_id, project_id, title, description, status, priority, assignee_id, due_date, position, created_by, completed_at)
			values($1,$2,$3,coalesce($4,''),coalesce($5,'todo'),coalesce($6,'medium'),$7,$8,
			coalesce($9, (select coalesce(max(position), 0) + 1 from tasks where project_id = $2::uuid)), $10,
			case when $5 = 'done' then now() end) returning id`,
			actor.OrgID, *in.ProjectID, *in.Title, in.Description, in.Status, in.Priority, ref.Null(in.AssigneeID), dateArg(in.DueDate), in.Position, actor.UserID).Scan(&id)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, actor, "create", "task", id, "Created task "+*in.Title)
	})
	if err != nil {
		return err
	}
	t, err := s.getTask(r, id)
	if err != nil {
		return err
	}
	return httpx.Created(w, t)
}

func (s *Service) UpdateTask(w http.ResponseWriter, r *http.Request) error {
	var in taskInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.ProjectID != nil {
		return httpx.Invalid(map[string]string{"project_id": "Tasks can't move between projects"})
	}
	if err := s.validateTask(r, &in, false); err != nil {
		return err
	}
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var before string
		err := tx.QueryRow(ctx, `select status from tasks where org_id = $1 and id::text = $2 for update`, org.FromContext(ctx).OrgID, id).Scan(&before)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `update tasks set title = coalesce($2, title), description = coalesce($3, description), status = coalesce($4, status),
			priority = coalesce($5, priority), assignee_id = case when $6::boolean then $7::uuid else assignee_id end,
			due_date = case when $8::boolean then $9::date else due_date end, position = coalesce($10, position),
			completed_at = case when coalesce($4, status) = 'done' then coalesce(completed_at, now()) else null end, updated_at = now()
			where id::text = $1`, id, in.Title, in.Description, in.Status, in.Priority, in.AssigneeID != nil, ref.Null(in.AssigneeID),
			in.DueDate != nil, dateArg(in.DueDate), in.Position)
		if err != nil {
			return err
		}
		summary := "Updated task"
		if in.Status != nil && *in.Status != before {
			summary = fmt.Sprintf("Moved task from %s to %s", strings.ReplaceAll(before, "_", " "), strings.ReplaceAll(*in.Status, "_", " "))
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "update", "task", id, summary)
	})
	if err != nil {
		return err
	}
	return s.GetTask(w, r)
}

func (s *Service) DeleteTask(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var title string
		if err := tx.QueryRow(ctx, `delete from tasks where org_id = $1 and id::text = $2 returning title`, org.FromContext(ctx).OrgID, id).Scan(&title); err != nil {
			return err
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "delete", "task", id, "Deleted task "+title)
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

type Comment struct {
	ID       string    `json:"id"`
	UserID   *string   `json:"user_id"`
	UserName *string   `json:"user_name"`
	Body     string    `json:"body"`
	Created  time.Time `json:"created_at"`
}

func (s *Service) Comments(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.Pool.Query(r.Context(), `select c.id, c.user_id, u.name, c.body, c.created_at from task_comments c left join users u on u.id = c.user_id
		where c.org_id = $1 and c.task_id::text = $2 order by c.created_at`, org.FromContext(r.Context()).OrgID, chi.URLParam(r, "id"))
	if err != nil {
		return err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Comment, error) {
		var c Comment
		return c, row.Scan(&c.ID, &c.UserID, &c.UserName, &c.Body, &c.Created)
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Comment]{Items: items, Total: len(items)})
}

func (s *Service) AddComment(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Body string `json:"body"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Body = strings.TrimSpace(in.Body)
	if in.Body == "" {
		return httpx.Invalid(map[string]string{"body": "Write a comment"})
	}
	ctx := r.Context()
	actor := org.Actor(ctx)
	taskID := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `insert into task_comments(org_id, task_id, user_id, body) select $1, id, $3, $4 from tasks where org_id = $1 and id::text = $2`,
			actor.OrgID, taskID, actor.UserID, in.Body)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound()
		}
		return audit.Record(ctx, tx, actor, "comment", "task", taskID, "Commented on task")
	})
	if err != nil {
		return err
	}
	return s.Comments(w, r)
}

type TimeEntry struct {
	ID        string     `json:"id"`
	ProjectID string     `json:"project_id"`
	TaskID    *string    `json:"task_id"`
	TaskTitle *string    `json:"task_title"`
	UserID    *string    `json:"user_id"`
	UserName  *string    `json:"user_name"`
	Date      httpx.Date `json:"date"`
	Minutes   int        `json:"minutes"`
	Note      string     `json:"note"`
	Billable  bool       `json:"billable"`
}

func (s *Service) ListTime(w http.ResponseWriter, r *http.Request) error {
	pg := httpx.ParsePage(r)
	q := r.URL.Query()
	rows, err := s.Pool.Query(r.Context(), `select e.id, e.project_id, e.task_id, t.title, e.user_id, u.name, e.date, e.minutes, e.note, e.billable, count(*) over()
		from time_entries e left join tasks t on t.id = e.task_id left join users u on u.id = e.user_id
		where e.org_id = $1 and ($2 = '' or e.project_id::text = $2) and ($3 = '' or e.task_id::text = $3)
		order by e.date desc, e.created_at desc limit $4 offset $5`, org.FromContext(r.Context()).OrgID, q.Get("project_id"), q.Get("task_id"), pg.Limit, pg.Offset)
	if err != nil {
		return err
	}
	total := 0
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (TimeEntry, error) {
		var e TimeEntry
		var d time.Time
		err := row.Scan(&e.ID, &e.ProjectID, &e.TaskID, &e.TaskTitle, &e.UserID, &e.UserName, &d, &e.Minutes, &e.Note, &e.Billable, &total)
		e.Date = httpx.Date{Time: d}
		return e, err
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[TimeEntry]{Items: items, Total: total})
}

func (s *Service) LogTime(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		ProjectID string      `json:"project_id"`
		TaskID    *string     `json:"task_id"`
		Date      *httpx.Date `json:"date"`
		Minutes   int         `json:"minutes"`
		Note      string      `json:"note"`
		Billable  *bool       `json:"billable"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	actor := org.Actor(ctx)
	v := httpx.V{}
	v.Check(in.Minutes > 0 && in.Minutes <= 1440, "minutes", "Log between 1 minute and 24 hours")
	v.Require("project_id", in.ProjectID, "Pick a project")
	if err := ref.Check(ctx, s.Pool, actor.OrgID, v, "project_id", "project", &in.ProjectID); err != nil {
		return err
	}
	if in.TaskID != nil && *in.TaskID != "" {
		var ok bool
		if err := s.Pool.QueryRow(ctx, `select exists(select 1 from tasks where org_id = $1 and id::text = $2 and project_id::text = $3)`, actor.OrgID, *in.TaskID, in.ProjectID).Scan(&ok); err != nil {
			return err
		}
		v.Check(ok, "task_id", "Pick a task from this project")
	}
	if err := v.Err(); err != nil {
		return err
	}
	date := time.Now()
	if in.Date != nil && !in.Date.IsZero() {
		date = in.Date.Time
	}
	billable := in.Billable == nil || *in.Billable
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var id string
		if err := tx.QueryRow(ctx, `insert into time_entries(org_id, project_id, task_id, user_id, date, minutes, note, billable) values($1,$2,$3,$4,$5,$6,$7,$8) returning id`,
			actor.OrgID, in.ProjectID, ref.Null(in.TaskID), actor.UserID, date, in.Minutes, strings.TrimSpace(in.Note), billable).Scan(&id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, actor, "create", "time_entry", id, fmt.Sprintf("Logged %dh %02dm", in.Minutes/60, in.Minutes%60))
	})
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusCreated)
	return nil
}

func (s *Service) DeleteTime(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	actor := org.Actor(ctx)
	sc := org.FromContext(ctx)
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var owner *string
		if err := tx.QueryRow(ctx, `select user_id::text from time_entries where org_id = $1 and id::text = $2`, actor.OrgID, id).Scan(&owner); err != nil {
			return err
		}
		if (owner == nil || *owner != actor.UserID) && !sc.Role.AtLeast(org.Admin) {
			return httpx.Forbidden()
		}
		if _, err := tx.Exec(ctx, `delete from time_entries where id::text = $1`, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, actor, "delete", "time_entry", id, "Removed time entry")
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

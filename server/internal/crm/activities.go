package crm

import (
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

type Activity struct {
	ID          string     `json:"id"`
	Kind        string     `json:"kind"`
	Subject     string     `json:"subject"`
	Body        string     `json:"body"`
	DueAt       *time.Time `json:"due_at"`
	DoneAt      *time.Time `json:"done_at"`
	DealID      *string    `json:"deal_id"`
	DealTitle   *string    `json:"deal_title"`
	ContactID   *string    `json:"contact_id"`
	ContactName *string    `json:"contact_name"`
	CompanyID   *string    `json:"company_id"`
	CompanyName *string    `json:"company_name"`
	OwnerID     *string    `json:"owner_id"`
	OwnerName   *string    `json:"owner_name"`
	Created     time.Time  `json:"created_at"`
}

const activitySelect = `select a.id, a.kind, a.subject, a.body, a.due_at, a.done_at, a.deal_id, d.title, a.contact_id,
	nullif(trim(ct.first_name || ' ' || ct.last_name), ''), a.company_id, co.name, a.owner_id, u.name, a.created_at, count(*) over()
	from activities a left join deals d on d.id = a.deal_id left join contacts ct on ct.id = a.contact_id
	left join companies co on co.id = a.company_id left join users u on u.id = a.owner_id`

func scanActivity(row pgx.CollectableRow, total *int) (Activity, error) {
	var a Activity
	return a, row.Scan(&a.ID, &a.Kind, &a.Subject, &a.Body, &a.DueAt, &a.DoneAt, &a.DealID, &a.DealTitle, &a.ContactID, &a.ContactName,
		&a.CompanyID, &a.CompanyName, &a.OwnerID, &a.OwnerName, &a.Created, total)
}

func (s *Service) ListActivities(w http.ResponseWriter, r *http.Request) error {
	p := httpx.ParsePage(r)
	q := r.URL.Query()
	orgID := org.FromContext(r.Context()).OrgID
	state := q.Get("state")
	mine := ""
	if q.Get("mine") == "true" {
		mine = org.Actor(r.Context()).UserID
	}
	rows, err := s.Pool.Query(r.Context(), activitySelect+` where a.org_id = $1
		and ($2 = '' or a.deal_id::text = $2) and ($3 = '' or a.contact_id::text = $3) and ($4 = '' or a.company_id::text = $4)
		and ($5 = '' or ($5 = 'open' and a.done_at is null) or ($5 = 'done' and a.done_at is not null)
			or ($5 = 'overdue' and a.done_at is null and a.due_at < now()))
		and ($6 = '' or a.owner_id::text = $6)
		order by (a.done_at is not null), a.due_at nulls last, a.created_at desc limit $7 offset $8`,
		orgID, q.Get("deal_id"), q.Get("contact_id"), q.Get("company_id"), state, mine, p.Limit, p.Offset)
	if err != nil {
		return err
	}
	total := 0
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Activity, error) { return scanActivity(row, &total) })
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Activity]{Items: items, Total: total})
}

func (s *Service) getActivity(r *http.Request, id string) (Activity, error) {
	rows, err := s.Pool.Query(r.Context(), activitySelect+` where a.org_id = $1 and a.id::text = $2`, org.FromContext(r.Context()).OrgID, id)
	if err != nil {
		return Activity{}, err
	}
	total := 0
	return pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Activity, error) { return scanActivity(row, &total) })
}

type activityInput struct {
	Kind      *string    `json:"kind"`
	Subject   *string    `json:"subject"`
	Body      *string    `json:"body"`
	DueAt     *time.Time `json:"due_at"`
	Done      *bool      `json:"done"`
	DealID    *string    `json:"deal_id"`
	ContactID *string    `json:"contact_id"`
	CompanyID *string    `json:"company_id"`
	OwnerID   *string    `json:"owner_id"`
}

func (s *Service) validateActivity(r *http.Request, in *activityInput, creating bool) error {
	v := httpx.V{}
	if creating || in.Subject != nil {
		t := ""
		if in.Subject != nil {
			t = strings.TrimSpace(*in.Subject)
			in.Subject = &t
		}
		v.Require("subject", t, "Add a subject")
	}
	if creating || in.Kind != nil {
		k := ""
		if in.Kind != nil {
			k = *in.Kind
		}
		v.Check(k == "call" || k == "meeting" || k == "task" || k == "note", "kind", "Choose call, meeting, task or note")
	}
	ctx := r.Context()
	orgID := org.FromContext(ctx).OrgID
	for _, c := range []struct {
		kind, field string
		id          *string
	}{{"deal", "deal_id", in.DealID}, {"company", "company_id", in.CompanyID}, {"contact", "contact_id", in.ContactID}, {"user", "owner_id", in.OwnerID}} {
		if err := owned(ctx, s.Pool, orgID, c.kind, c.field, c.id, v); err != nil {
			return err
		}
	}
	return v.Err()
}

func (s *Service) CreateActivity(w http.ResponseWriter, r *http.Request) error {
	var in activityInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.OwnerID == nil {
		me := org.Actor(r.Context()).UserID
		in.OwnerID = &me
	}
	if err := s.validateActivity(r, &in, true); err != nil {
		return err
	}
	ctx := r.Context()
	done := in.Done != nil && *in.Done || *in.Kind == "note"
	var id string
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `insert into activities(org_id, kind, subject, body, due_at, done_at, deal_id, contact_id, company_id, owner_id)
			values($1,$2,$3,coalesce($4,''),$5,case when $6 then now() end,$7,$8,$9,$10) returning id`,
			org.FromContext(ctx).OrgID, *in.Kind, *in.Subject, in.Body, in.DueAt, done, nullable(in.DealID), nullable(in.ContactID),
			nullable(in.CompanyID), nullable(in.OwnerID)).Scan(&id)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "create", "activity", id, "Logged "+*in.Kind+": "+*in.Subject)
	})
	if err != nil {
		return err
	}
	a, err := s.getActivity(r, id)
	if err != nil {
		return err
	}
	return httpx.Created(w, a)
}

func (s *Service) UpdateActivity(w http.ResponseWriter, r *http.Request) error {
	var in activityInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := s.validateActivity(r, &in, false); err != nil {
		return err
	}
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update activities set kind = coalesce($3, kind), subject = coalesce($4, subject), body = coalesce($5, body),
			due_at = case when $6::boolean then $7::timestamptz else due_at end,
			done_at = case when $8::boolean is null then done_at when $8 then coalesce(done_at, now()) else null end,
			owner_id = case when $9::boolean then $10::uuid else owner_id end
			where org_id = $1 and id::text = $2`,
			org.FromContext(ctx).OrgID, id, in.Kind, in.Subject, in.Body, in.DueAt != nil, in.DueAt, in.Done, in.OwnerID != nil, nullable(in.OwnerID))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound()
		}
		summary := "Updated activity"
		if in.Done != nil && *in.Done {
			summary = "Completed activity"
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "update", "activity", id, summary)
	})
	if err != nil {
		return err
	}
	a, err := s.getActivity(r, id)
	if err != nil {
		return err
	}
	return httpx.OK(w, a)
}

func (s *Service) DeleteActivity(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `delete from activities where org_id = $1 and id::text = $2`, org.FromContext(ctx).OrgID, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound()
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "delete", "activity", id, "Deleted activity")
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

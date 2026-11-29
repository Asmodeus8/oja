package desk

import (
	"context"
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
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	Pool *pgxpool.Pool
}

var defaultSLA = []struct {
	Priority          string
	First, Resolution int
}{{"urgent", 1, 8}, {"high", 4, 24}, {"medium", 8, 72}, {"low", 24, 168}}

func Bootstrap(ctx context.Context, tx pgx.Tx, orgID string) error {
	for _, p := range defaultSLA {
		if _, err := tx.Exec(ctx, `insert into sla_policies(org_id, priority, first_response_hours, resolution_hours) values($1,$2,$3,$4)`,
			orgID, p.Priority, p.First, p.Resolution); err != nil {
			return err
		}
	}
	return nil
}

type Ticket struct {
	ID                 string     `json:"id"`
	Number             string     `json:"number"`
	Subject            string     `json:"subject"`
	Status             string     `json:"status"`
	Priority           string     `json:"priority"`
	Channel            string     `json:"channel"`
	CompanyID          *string    `json:"company_id"`
	CompanyName        *string    `json:"company_name"`
	ContactID          *string    `json:"contact_id"`
	ContactName        *string    `json:"contact_name"`
	ContactEmail       *string    `json:"contact_email"`
	AssigneeID         *string    `json:"assignee_id"`
	AssigneeName       *string    `json:"assignee_name"`
	FirstResponseDue   time.Time  `json:"first_response_due"`
	ResolutionDue      time.Time  `json:"resolution_due"`
	FirstRespondedAt   *time.Time `json:"first_responded_at"`
	ResolvedAt         *time.Time `json:"resolved_at"`
	FirstResponseBreak bool       `json:"first_response_breached"`
	ResolutionBreach   bool       `json:"resolution_breached"`
	Messages           int        `json:"messages"`
	LastActivity       time.Time  `json:"last_activity_at"`
	Created            time.Time  `json:"created_at"`
	Updated            time.Time  `json:"updated_at"`
	Thread             []Message  `json:"thread,omitempty"`
}

type Message struct {
	ID       string    `json:"id"`
	Kind     string    `json:"kind"`
	UserID   *string   `json:"user_id"`
	UserName *string   `json:"user_name"`
	Body     string    `json:"body"`
	Created  time.Time `json:"created_at"`
}

const ticketSelect = `select t.id, t.number, t.subject, t.status, t.priority, t.channel, t.company_id, co.name, t.contact_id,
	nullif(trim(ct.first_name || ' ' || ct.last_name), ''), nullif(ct.email, ''), t.assignee_id, u.name,
	t.first_response_due, t.resolution_due, t.first_responded_at, t.resolved_at,
	coalesce(t.first_responded_at, now()) > t.first_response_due,
	t.status not in ('resolved','closed') and now() > t.resolution_due or t.resolved_at > t.resolution_due,
	(select count(*) from ticket_messages m where m.ticket_id = t.id),
	coalesce((select max(created_at) from ticket_messages m where m.ticket_id = t.id), t.created_at),
	t.created_at, t.updated_at, count(*) over()
	from tickets t left join companies co on co.id = t.company_id left join contacts ct on ct.id = t.contact_id left join users u on u.id = t.assignee_id`

func scanTicket(row pgx.CollectableRow, total *int) (Ticket, error) {
	var t Ticket
	var resBreach *bool
	err := row.Scan(&t.ID, &t.Number, &t.Subject, &t.Status, &t.Priority, &t.Channel, &t.CompanyID, &t.CompanyName, &t.ContactID, &t.ContactName,
		&t.ContactEmail, &t.AssigneeID, &t.AssigneeName, &t.FirstResponseDue, &t.ResolutionDue, &t.FirstRespondedAt, &t.ResolvedAt,
		&t.FirstResponseBreak, &resBreach, &t.Messages, &t.LastActivity, &t.Created, &t.Updated, total)
	t.ResolutionBreach = resBreach != nil && *resBreach
	return t, err
}

func (s *Service) List(w http.ResponseWriter, r *http.Request) error {
	pg := httpx.ParsePage(r)
	q := r.URL.Query()
	assignee := q.Get("assignee_id")
	if q.Get("mine") == "true" {
		assignee = org.Actor(r.Context()).UserID
	}
	view := q.Get("view")
	rows, err := s.Pool.Query(r.Context(), ticketSelect+` where t.org_id = $1
		and ($2 = '' or t.subject ilike '%'||$2||'%' or t.number ilike '%'||$2||'%' or co.name ilike '%'||$2||'%')
		and ($3 = '' or t.status = $3) and ($4 = '' or t.assignee_id::text = $4) and ($5 = '' or t.priority = $5)
		and ($6 = '' or ($6 = 'active' and t.status in ('open','pending'))
			or ($6 = 'unassigned' and t.assignee_id is null and t.status in ('open','pending'))
			or ($6 = 'breached' and t.status in ('open','pending') and (now() > t.resolution_due or (t.first_responded_at is null and now() > t.first_response_due))))
		and ($7 = '' or t.company_id::text = $7)
		order by case t.status when 'open' then 0 when 'pending' then 1 when 'resolved' then 2 else 3 end,
			case t.priority when 'urgent' then 0 when 'high' then 1 when 'medium' then 2 else 3 end, t.created_at desc
		limit $8 offset $9`, org.FromContext(r.Context()).OrgID, pg.Q, q.Get("status"), assignee, q.Get("priority"), view, q.Get("company_id"), pg.Limit, pg.Offset)
	if err != nil {
		return err
	}
	total := 0
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Ticket, error) { return scanTicket(row, &total) })
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Ticket]{Items: items, Total: total})
}

func (s *Service) load(ctx context.Context, orgID, id string) (Ticket, error) {
	rows, err := s.Pool.Query(ctx, ticketSelect+` where t.org_id = $1 and t.id::text = $2`, orgID, id)
	if err != nil {
		return Ticket{}, err
	}
	total := 0
	t, err := pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Ticket, error) { return scanTicket(row, &total) })
	if err != nil {
		return t, err
	}
	mrows, err := s.Pool.Query(ctx, `select m.id, m.kind, m.user_id, u.name, m.body, m.created_at from ticket_messages m left join users u on u.id = m.user_id
		where m.ticket_id = $1 order by m.created_at`, t.ID)
	if err != nil {
		return t, err
	}
	t.Thread, err = pgx.CollectRows(mrows, func(row pgx.CollectableRow) (Message, error) {
		var m Message
		return m, row.Scan(&m.ID, &m.Kind, &m.UserID, &m.UserName, &m.Body, &m.Created)
	})
	return t, err
}

func (s *Service) Get(w http.ResponseWriter, r *http.Request) error {
	t, err := s.load(r.Context(), org.FromContext(r.Context()).OrgID, chi.URLParam(r, "id"))
	if err != nil {
		return err
	}
	return httpx.OK(w, t)
}

var (
	priorities = map[string]bool{"low": true, "medium": true, "high": true, "urgent": true}
	channels   = map[string]bool{"email": true, "phone": true, "web": true, "whatsapp": true, "walk_in": true}
	statuses   = map[string]bool{"open": true, "pending": true, "resolved": true, "closed": true}
)

type ticketInput struct {
	Subject    *string `json:"subject"`
	Body       *string `json:"description"`
	Priority   *string `json:"priority"`
	Channel    *string `json:"channel"`
	Status     *string `json:"status"`
	CompanyID  *string `json:"company_id"`
	ContactID  *string `json:"contact_id"`
	AssigneeID *string `json:"assignee_id"`
}

func (s *Service) validate(r *http.Request, in *ticketInput, creating bool) error {
	v := httpx.V{}
	if creating || in.Subject != nil {
		v.Require("subject", ref.Trim(&in.Subject), "Add a subject")
	}
	if creating {
		v.Require("description", ref.Trim(&in.Body), "Describe the problem")
	}
	if in.Priority != nil {
		v.Check(priorities[*in.Priority], "priority", "Choose a valid priority")
	}
	if in.Channel != nil {
		v.Check(channels[*in.Channel], "channel", "Choose a valid channel")
	}
	if in.Status != nil {
		v.Check(statuses[*in.Status], "status", "Choose a valid status")
	}
	ctx := r.Context()
	orgID := org.FromContext(ctx).OrgID
	for _, c := range []struct {
		field, kind string
		id          *string
	}{{"company_id", "company", in.CompanyID}, {"contact_id", "contact", in.ContactID}, {"assignee_id", "user", in.AssigneeID}} {
		if err := ref.Check(ctx, s.Pool, orgID, v, c.field, c.kind, c.id); err != nil {
			return err
		}
	}
	return v.Err()
}

func (s *Service) Create(w http.ResponseWriter, r *http.Request) error {
	var in ticketInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := s.validate(r, &in, true); err != nil {
		return err
	}
	priority, channel := "medium", "email"
	if in.Priority != nil {
		priority = *in.Priority
	}
	if in.Channel != nil {
		channel = *in.Channel
	}
	ctx := r.Context()
	actor := org.Actor(ctx)
	if in.CompanyID == nil && in.ContactID != nil && *in.ContactID != "" {
		var company *string
		if err := s.Pool.QueryRow(ctx, `select company_id::text from contacts where id::text = $1`, *in.ContactID).Scan(&company); err != nil {
			return err
		}
		in.CompanyID = company
	}
	var id string
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var first, resolution int
		if err := tx.QueryRow(ctx, `select first_response_hours, resolution_hours from sla_policies where org_id = $1 and priority = $2`, actor.OrgID, priority).
			Scan(&first, &resolution); err != nil {
			return err
		}
		n, err := db.NextNumber(ctx, tx, actor.OrgID, "ticket")
		if err != nil {
			return err
		}
		number := fmt.Sprintf("TCK-%05d", n)
		now := time.Now()
		if err := tx.QueryRow(ctx, `insert into tickets(org_id, number, subject, priority, channel, company_id, contact_id, assignee_id, first_response_due, resolution_due, created_by)
			values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) returning id`, actor.OrgID, number, *in.Subject, priority, channel, ref.Null(in.CompanyID),
			ref.Null(in.ContactID), ref.Null(in.AssigneeID), now.Add(time.Duration(first)*time.Hour), now.Add(time.Duration(resolution)*time.Hour), actor.UserID).Scan(&id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `insert into ticket_messages(org_id, ticket_id, kind, body) values($1,$2,'customer',$3)`, actor.OrgID, id, *in.Body); err != nil {
			return err
		}
		return audit.Record(ctx, tx, actor, "create", "ticket", id, "Opened "+number+": "+*in.Subject)
	})
	if err != nil {
		return err
	}
	t, err := s.load(ctx, actor.OrgID, id)
	if err != nil {
		return err
	}
	return httpx.Created(w, t)
}

func (s *Service) Update(w http.ResponseWriter, r *http.Request) error {
	var in ticketInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.Body != nil {
		return httpx.Invalid(map[string]string{"description": "Add a message to the thread instead"})
	}
	if err := s.validate(r, &in, false); err != nil {
		return err
	}
	ctx := r.Context()
	actor := org.Actor(ctx)
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var number, status, priority string
		var created time.Time
		if err := tx.QueryRow(ctx, `select number, status, priority, created_at from tickets where org_id = $1 and id::text = $2 for update`, actor.OrgID, id).
			Scan(&number, &status, &priority, &created); err != nil {
			return err
		}
		if in.Priority != nil && *in.Priority != priority {
			var first, resolution int
			if err := tx.QueryRow(ctx, `select first_response_hours, resolution_hours from sla_policies where org_id = $1 and priority = $2`, actor.OrgID, *in.Priority).
				Scan(&first, &resolution); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `update tickets set priority = $2, first_response_due = $3, resolution_due = $4 where id = $1::uuid`, id, *in.Priority,
				created.Add(time.Duration(first)*time.Hour), created.Add(time.Duration(resolution)*time.Hour)); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `update tickets set subject = coalesce($2, subject), channel = coalesce($3, channel), status = coalesce($4, status),
			company_id = case when $5::boolean then $6::uuid else company_id end,
			contact_id = case when $7::boolean then $8::uuid else contact_id end,
			assignee_id = case when $9::boolean then $10::uuid else assignee_id end,
			resolved_at = case when coalesce($4, status) in ('resolved','closed') then coalesce(resolved_at, now()) else null end,
			updated_at = now() where id = $1::uuid`, id, in.Subject, in.Channel, in.Status, in.CompanyID != nil, ref.Null(in.CompanyID),
			in.ContactID != nil, ref.Null(in.ContactID), in.AssigneeID != nil, ref.Null(in.AssigneeID))
		if err != nil {
			return err
		}
		summary := "Updated " + number
		if in.Status != nil && *in.Status != status {
			summary = fmt.Sprintf("%s: %s to %s", number, status, *in.Status)
		}
		return audit.Record(ctx, tx, actor, "update", "ticket", id, summary)
	})
	if err != nil {
		return err
	}
	return s.Get(w, r)
}

func (s *Service) AddMessage(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Kind   string  `json:"kind"`
		Body   string  `json:"body"`
		Status *string `json:"status"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Body = strings.TrimSpace(in.Body)
	v := httpx.V{}
	v.Require("body", in.Body, "Write a message")
	v.Check(in.Kind == "reply" || in.Kind == "note" || in.Kind == "customer", "kind", "Choose reply, note or customer")
	if in.Status != nil {
		v.Check(statuses[*in.Status], "status", "Choose a valid status")
	}
	if err := v.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	actor := org.Actor(ctx)
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var ticketID, number, status string
		if err := tx.QueryRow(ctx, `select id, number, status from tickets where org_id = $1 and id::text = $2 for update`, actor.OrgID, id).Scan(&ticketID, &number, &status); err != nil {
			return err
		}
		var user any
		if in.Kind != "customer" {
			user = actor.UserID
		}
		if _, err := tx.Exec(ctx, `insert into ticket_messages(org_id, ticket_id, kind, user_id, body) values($1,$2,$3,$4,$5)`, actor.OrgID, ticketID, in.Kind, user, in.Body); err != nil {
			return err
		}
		next := status
		switch in.Kind {
		case "reply":
			if status == "open" {
				next = "pending"
			}
			if _, err := tx.Exec(ctx, `update tickets set first_responded_at = coalesce(first_responded_at, now()) where id = $1`, ticketID); err != nil {
				return err
			}
		case "customer":
			if status != "open" {
				next = "open"
			}
		}
		if in.Status != nil {
			next = *in.Status
		}
		if _, err := tx.Exec(ctx, `update tickets set status = $2, updated_at = now(),
			resolved_at = case when $2 in ('resolved','closed') then coalesce(resolved_at, now()) else null end where id = $1`, ticketID, next); err != nil {
			return err
		}
		label := map[string]string{"reply": "Replied on ", "note": "Added a note on ", "customer": "Customer wrote on "}[in.Kind]
		return audit.Record(ctx, tx, actor, in.Kind, "ticket", ticketID, label+number)
	})
	if err != nil {
		return err
	}
	return s.Get(w, r)
}

type SLA struct {
	Priority   string `json:"priority"`
	First      int    `json:"first_response_hours"`
	Resolution int    `json:"resolution_hours"`
}

func (s *Service) ListSLA(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.Pool.Query(r.Context(), `select priority, first_response_hours, resolution_hours from sla_policies where org_id = $1
		order by case priority when 'urgent' then 0 when 'high' then 1 when 'medium' then 2 else 3 end`, org.FromContext(r.Context()).OrgID)
	if err != nil {
		return err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (SLA, error) {
		var x SLA
		return x, row.Scan(&x.Priority, &x.First, &x.Resolution)
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[SLA]{Items: items, Total: len(items)})
}

func (s *Service) UpdateSLA(w http.ResponseWriter, r *http.Request) error {
	var in []SLA
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	v := httpx.V{}
	for _, x := range in {
		v.Check(priorities[x.Priority], x.Priority, "Unknown priority")
		v.Check(x.First > 0 && x.Resolution >= x.First, x.Priority, "Resolution must be at least the first response time")
	}
	if err := v.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	actor := org.Actor(ctx)
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		for _, x := range in {
			if _, err := tx.Exec(ctx, `update sla_policies set first_response_hours = $3, resolution_hours = $4 where org_id = $1 and priority = $2`,
				actor.OrgID, x.Priority, x.First, x.Resolution); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, actor, "update", "sla", nil, "Updated SLA targets")
	})
	if err != nil {
		return err
	}
	return s.ListSLA(w, r)
}

type Summary struct {
	Open            int64   `json:"open"`
	Pending         int64   `json:"pending"`
	Unassigned      int64   `json:"unassigned"`
	Breached        int64   `json:"breached"`
	ResolvedWeek    int64   `json:"resolved_this_week"`
	AvgFirstMinutes float64 `json:"avg_first_response_minutes"`
	SLAMet          float64 `json:"sla_met_rate"`
}

func (s *Service) Summary(w http.ResponseWriter, r *http.Request) error {
	var out Summary
	err := s.Pool.QueryRow(r.Context(), `select
		count(*) filter (where status = 'open'),
		count(*) filter (where status = 'pending'),
		count(*) filter (where assignee_id is null and status in ('open','pending')),
		count(*) filter (where status in ('open','pending') and (now() > resolution_due or (first_responded_at is null and now() > first_response_due))),
		count(*) filter (where resolved_at > now() - interval '7 days'),
		coalesce(avg(extract(epoch from first_responded_at - created_at) / 60) filter (where first_responded_at > now() - interval '30 days'), 0),
		coalesce(avg(case when resolved_at <= resolution_due then 1.0 else 0.0 end) filter (where resolved_at > now() - interval '30 days'), 0)
		from tickets where org_id = $1`, org.FromContext(r.Context()).OrgID).
		Scan(&out.Open, &out.Pending, &out.Unassigned, &out.Breached, &out.ResolvedWeek, &out.AvgFirstMinutes, &out.SLAMet)
	if err != nil {
		return err
	}
	return httpx.OK(w, out)
}

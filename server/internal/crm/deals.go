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

type Stage struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Position    int    `json:"position"`
	Probability int    `json:"probability"`
	Kind        string `json:"kind"`
}

func (s *Service) ListStages(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.Pool.Query(r.Context(), `select id, name, position, probability, kind from pipeline_stages where org_id = $1 order by position`,
		org.FromContext(r.Context()).OrgID)
	if err != nil {
		return err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Stage, error) {
		var st Stage
		return st, row.Scan(&st.ID, &st.Name, &st.Position, &st.Probability, &st.Kind)
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Stage]{Items: items, Total: len(items)})
}

type stageInput struct {
	Name        *string `json:"name"`
	Probability *int    `json:"probability"`
	Kind        *string `json:"kind"`
	Position    *int    `json:"position"`
}

func validateStage(in *stageInput, creating bool) error {
	v := httpx.V{}
	if creating || in.Name != nil {
		name := ""
		if in.Name != nil {
			name = strings.TrimSpace(*in.Name)
			in.Name = &name
		}
		v.Require("name", name, "Name the stage")
	}
	if in.Probability != nil {
		v.Check(*in.Probability >= 0 && *in.Probability <= 100, "probability", "Use 0 to 100")
	}
	if in.Kind != nil {
		v.Check(*in.Kind == "open" || *in.Kind == "won" || *in.Kind == "lost", "kind", "Choose open, won or lost")
	}
	return v.Err()
}

func (s *Service) CreateStage(w http.ResponseWriter, r *http.Request) error {
	var in stageInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := validateStage(&in, true); err != nil {
		return err
	}
	ctx := r.Context()
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var id string
		err := tx.QueryRow(ctx, `insert into pipeline_stages(org_id, name, position, probability, kind)
			values($1, $2, coalesce($3, (select coalesce(max(position), -1) + 1 from pipeline_stages where org_id = $1)), coalesce($4, 0), coalesce($5, 'open')) returning id`,
			org.FromContext(ctx).OrgID, *in.Name, in.Position, in.Probability, in.Kind).Scan(&id)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "create", "stage", id, "Added pipeline stage "+*in.Name)
	})
	if err != nil {
		return err
	}
	return s.ListStages(w, r)
}

func (s *Service) UpdateStage(w http.ResponseWriter, r *http.Request) error {
	var in stageInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := validateStage(&in, false); err != nil {
		return err
	}
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update pipeline_stages set name = coalesce($3, name), probability = coalesce($4, probability),
			kind = coalesce($5, kind), position = coalesce($6, position) where org_id = $1 and id::text = $2`,
			org.FromContext(ctx).OrgID, id, in.Name, in.Probability, in.Kind, in.Position)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound()
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "update", "stage", id, "Updated pipeline stage")
	})
	if err != nil {
		return err
	}
	return s.ListStages(w, r)
}

func (s *Service) DeleteStage(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx, `select count(*) from deals where org_id = $1 and stage_id::text = $2`, org.FromContext(ctx).OrgID, id).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return httpx.Conflict("Move this stage's deals somewhere else first")
		}
		tag, err := tx.Exec(ctx, `delete from pipeline_stages where org_id = $1 and id::text = $2`, org.FromContext(ctx).OrgID, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound()
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "delete", "stage", id, "Removed pipeline stage")
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

type Deal struct {
	ID            string      `json:"id"`
	Title         string      `json:"title"`
	Amount        int64       `json:"amount"`
	StageID       string      `json:"stage_id"`
	StageName     string      `json:"stage_name"`
	StageKind     string      `json:"stage_kind"`
	Probability   int         `json:"probability"`
	CompanyID     *string     `json:"company_id"`
	CompanyName   *string     `json:"company_name"`
	ContactID     *string     `json:"contact_id"`
	ContactName   *string     `json:"contact_name"`
	OwnerID       *string     `json:"owner_id"`
	OwnerName     *string     `json:"owner_name"`
	ExpectedClose *httpx.Date `json:"expected_close"`
	ClosedAt      *time.Time  `json:"closed_at"`
	Position      float64     `json:"position"`
	OpenTasks     int         `json:"open_activities"`
	Created       time.Time   `json:"created_at"`
	Updated       time.Time   `json:"updated_at"`
}

const dealSelect = `select d.id, d.title, d.amount, d.stage_id, st.name, st.kind, st.probability, d.company_id, co.name, d.contact_id,
	nullif(trim(ct.first_name || ' ' || ct.last_name), ''), d.owner_id, u.name, d.expected_close, d.closed_at, d.position,
	(select count(*) from activities a where a.deal_id = d.id and a.done_at is null), d.created_at, d.updated_at, count(*) over()
	from deals d join pipeline_stages st on st.id = d.stage_id left join companies co on co.id = d.company_id
	left join contacts ct on ct.id = d.contact_id left join users u on u.id = d.owner_id`

func scanDeal(row pgx.CollectableRow, total *int) (Deal, error) {
	var d Deal
	var expected *time.Time
	err := row.Scan(&d.ID, &d.Title, &d.Amount, &d.StageID, &d.StageName, &d.StageKind, &d.Probability, &d.CompanyID, &d.CompanyName,
		&d.ContactID, &d.ContactName, &d.OwnerID, &d.OwnerName, &expected, &d.ClosedAt, &d.Position, &d.OpenTasks, &d.Created, &d.Updated, total)
	if expected != nil {
		d.ExpectedClose = &httpx.Date{Time: *expected}
	}
	return d, err
}

func (s *Service) ListDeals(w http.ResponseWriter, r *http.Request) error {
	p := httpx.ParsePage(r)
	q := r.URL.Query()
	if q.Get("limit") == "" {
		p.Limit = 200
	}
	orgID := org.FromContext(r.Context()).OrgID
	rows, err := s.Pool.Query(r.Context(), dealSelect+` where d.org_id = $1 and ($2 = '' or d.title ilike '%'||$2||'%' or co.name ilike '%'||$2||'%')
		and ($3 = '' or d.stage_id::text = $3) and ($4 = '' or d.company_id::text = $4) and ($5 = '' or st.kind = $5)
		and ($6 = '' or d.contact_id::text = $6)
		order by st.position, d.position, d.created_at desc limit $7 offset $8`,
		orgID, p.Q, q.Get("stage_id"), q.Get("company_id"), q.Get("status"), q.Get("contact_id"), p.Limit, p.Offset)
	if err != nil {
		return err
	}
	total := 0
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Deal, error) { return scanDeal(row, &total) })
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Deal]{Items: items, Total: total})
}

func (s *Service) getDeal(r *http.Request, id string) (Deal, error) {
	rows, err := s.Pool.Query(r.Context(), dealSelect+` where d.org_id = $1 and d.id::text = $2`, org.FromContext(r.Context()).OrgID, id)
	if err != nil {
		return Deal{}, err
	}
	total := 0
	return pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Deal, error) { return scanDeal(row, &total) })
}

func (s *Service) GetDeal(w http.ResponseWriter, r *http.Request) error {
	d, err := s.getDeal(r, chi.URLParam(r, "id"))
	if err != nil {
		return err
	}
	return httpx.OK(w, d)
}

type dealInput struct {
	Title         *string     `json:"title"`
	Amount        *int64      `json:"amount"`
	StageID       *string     `json:"stage_id"`
	CompanyID     *string     `json:"company_id"`
	ContactID     *string     `json:"contact_id"`
	OwnerID       *string     `json:"owner_id"`
	ExpectedClose *httpx.Date `json:"expected_close"`
	Position      *float64    `json:"position"`
}

func (s *Service) validateDeal(r *http.Request, in *dealInput, creating bool) error {
	v := httpx.V{}
	if creating || in.Title != nil {
		t := ""
		if in.Title != nil {
			t = strings.TrimSpace(*in.Title)
			in.Title = &t
		}
		v.Require("title", t, "Give the deal a title")
	}
	if in.Amount != nil {
		v.Check(*in.Amount >= 0, "amount", "Amount can't be negative")
	}
	if creating {
		v.Check(in.StageID != nil && *in.StageID != "", "stage_id", "Pick a stage")
	}
	ctx := r.Context()
	orgID := org.FromContext(ctx).OrgID
	for _, c := range []struct {
		kind, field string
		id          *string
	}{{"stage", "stage_id", in.StageID}, {"company", "company_id", in.CompanyID}, {"contact", "contact_id", in.ContactID}, {"user", "owner_id", in.OwnerID}} {
		if err := owned(ctx, s.Pool, orgID, c.kind, c.field, c.id, v); err != nil {
			return err
		}
	}
	return v.Err()
}

func expected(d *httpx.Date) any {
	if d == nil || d.IsZero() {
		return nil
	}
	return d.Time
}

func (s *Service) CreateDeal(w http.ResponseWriter, r *http.Request) error {
	var in dealInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.OwnerID == nil {
		me := org.Actor(r.Context()).UserID
		in.OwnerID = &me
	}
	if err := s.validateDeal(r, &in, true); err != nil {
		return err
	}
	ctx := r.Context()
	var id string
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `insert into deals(org_id, title, amount, stage_id, company_id, contact_id, owner_id, expected_close, position, closed_at)
			values($1,$2,coalesce($3::bigint,0),$4,$5,$6,$7,$8,
			coalesce($9, (select coalesce(max(position), 0) + 1 from deals where org_id = $1 and stage_id = $4::uuid)),
			case when (select kind from pipeline_stages where id = $4::uuid) <> 'open' then now() end) returning id`,
			org.FromContext(ctx).OrgID, *in.Title, in.Amount, *in.StageID, nullable(in.CompanyID), nullable(in.ContactID), nullable(in.OwnerID),
			expected(in.ExpectedClose), in.Position).Scan(&id)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "create", "deal", id, "Created deal "+*in.Title)
	})
	if err != nil {
		return err
	}
	d, err := s.getDeal(r, id)
	if err != nil {
		return err
	}
	return httpx.Created(w, d)
}

func (s *Service) UpdateDeal(w http.ResponseWriter, r *http.Request) error {
	var in dealInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := s.validateDeal(r, &in, false); err != nil {
		return err
	}
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	orgID := org.FromContext(ctx).OrgID
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var oldStage, oldName string
		if err := tx.QueryRow(ctx, `select st.id, st.name from deals d join pipeline_stages st on st.id = d.stage_id where d.org_id = $1 and d.id::text = $2 for update of d`,
			orgID, id).Scan(&oldStage, &oldName); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `update deals set title = coalesce($3, title), amount = coalesce($4, amount), stage_id = coalesce($5::uuid, stage_id),
			company_id = case when $6::boolean then $7::uuid else company_id end,
			contact_id = case when $8::boolean then $9::uuid else contact_id end,
			owner_id = case when $10::boolean then $11::uuid else owner_id end,
			expected_close = case when $12::boolean then $13::date else expected_close end,
			position = coalesce($14, position), updated_at = now() where org_id = $1 and id::text = $2`,
			orgID, id, in.Title, in.Amount, nullable(in.StageID), in.CompanyID != nil, nullable(in.CompanyID), in.ContactID != nil, nullable(in.ContactID),
			in.OwnerID != nil, nullable(in.OwnerID), in.ExpectedClose != nil, expected(in.ExpectedClose), in.Position)
		if err != nil {
			return err
		}
		if in.StageID != nil && *in.StageID != oldStage {
			var newName, kind string
			if err := tx.QueryRow(ctx, `update deals d set closed_at = case when st.kind = 'open' then null else now() end from pipeline_stages st
				where d.id::text = $1 and st.id = d.stage_id returning st.name, st.kind`, id).Scan(&newName, &kind); err != nil {
				return err
			}
			return audit.Record(ctx, tx, org.Actor(ctx), "move", "deal", id, "Moved from "+oldName+" to "+newName)
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "update", "deal", id, "Updated deal")
	})
	if err != nil {
		return err
	}
	return s.GetDeal(w, r)
}

func (s *Service) DeleteDeal(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var title string
		if err := tx.QueryRow(ctx, `delete from deals where org_id = $1 and id::text = $2 returning title`, org.FromContext(ctx).OrgID, id).Scan(&title); err != nil {
			return err
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "delete", "deal", id, "Deleted deal "+title)
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

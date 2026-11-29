package crm

import (
	"context"
	"net/http"
	"time"

	"github.com/Asmodeus8/oja/server/internal/db"
	"github.com/Asmodeus8/oja/server/internal/httpx"
	"github.com/Asmodeus8/oja/server/internal/org"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	Pool *pgxpool.Pool
}

var defaultStages = []struct {
	Name        string
	Probability int
	Kind        string
}{
	{"New lead", 10, "open"},
	{"Qualified", 25, "open"},
	{"Site survey", 40, "open"},
	{"Proposal sent", 60, "open"},
	{"Negotiation", 80, "open"},
	{"Won", 100, "won"},
	{"Lost", 0, "lost"},
}

func Bootstrap(ctx context.Context, tx pgx.Tx, orgID string) error {
	for i, s := range defaultStages {
		if _, err := tx.Exec(ctx, `insert into pipeline_stages(org_id, name, position, probability, kind) values($1,$2,$3,$4,$5)`,
			orgID, s.Name, i, s.Probability, s.Kind); err != nil {
			return err
		}
	}
	return nil
}

var ownedTables = map[string]string{
	"company": "companies",
	"contact": "contacts",
	"deal":    "deals",
	"stage":   "pipeline_stages",
	"user":    "memberships",
}

func owned(ctx context.Context, q db.Q, orgID, kind, field string, id *string, v httpx.V) error {
	if id == nil || *id == "" {
		return nil
	}
	table := ownedTables[kind]
	col := "id"
	if kind == "user" {
		col = "user_id"
	}
	var ok bool
	err := q.QueryRow(ctx, `select exists(select 1 from `+table+` where org_id = $1 and `+col+`::text = $2)`, orgID, *id).Scan(&ok)
	if err != nil {
		return err
	}
	if !ok {
		v[field] = "Pick a valid " + kind
	}
	return nil
}

func nullable(s *string) any {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}

type Summary struct {
	OpenDeals     int64          `json:"open_deals"`
	OpenValue     int64          `json:"open_value"`
	WeightedValue int64          `json:"weighted_value"`
	WonThisMonth  int64          `json:"won_this_month"`
	WonValueMonth int64          `json:"won_value_this_month"`
	DueToday      int64          `json:"activities_due_today"`
	Overdue       int64          `json:"activities_overdue"`
	Companies     int64          `json:"companies"`
	Contacts      int64          `json:"contacts"`
	ByStage       []StageSummary `json:"by_stage"`
}

type StageSummary struct {
	StageID string `json:"stage_id"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Count   int64  `json:"count"`
	Value   int64  `json:"value"`
}

func (s *Service) Summary(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	orgID := org.FromContext(ctx).OrgID
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	dayEnd := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	var out Summary
	err := s.Pool.QueryRow(ctx, `select
		count(*) filter (where st.kind = 'open'),
		coalesce(sum(d.amount) filter (where st.kind = 'open'), 0),
		coalesce(sum(d.amount * st.probability / 100) filter (where st.kind = 'open'), 0)::bigint,
		count(*) filter (where st.kind = 'won' and d.closed_at >= $2),
		coalesce(sum(d.amount) filter (where st.kind = 'won' and d.closed_at >= $2), 0)
		from deals d join pipeline_stages st on st.id = d.stage_id where d.org_id = $1`, orgID, monthStart).
		Scan(&out.OpenDeals, &out.OpenValue, &out.WeightedValue, &out.WonThisMonth, &out.WonValueMonth)
	if err != nil {
		return err
	}
	err = s.Pool.QueryRow(ctx, `select
		count(*) filter (where done_at is null and due_at >= $2 and due_at < $3),
		count(*) filter (where done_at is null and due_at < $2)
		from activities where org_id = $1`, orgID, time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()), dayEnd).
		Scan(&out.DueToday, &out.Overdue)
	if err != nil {
		return err
	}
	if err := s.Pool.QueryRow(ctx, `select (select count(*) from companies where org_id = $1), (select count(*) from contacts where org_id = $1)`, orgID).
		Scan(&out.Companies, &out.Contacts); err != nil {
		return err
	}
	rows, err := s.Pool.Query(ctx, `select st.id, st.name, st.kind, count(d.id), coalesce(sum(d.amount), 0)
		from pipeline_stages st left join deals d on d.stage_id = st.id where st.org_id = $1 group by st.id order by st.position`, orgID)
	if err != nil {
		return err
	}
	out.ByStage, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (StageSummary, error) {
		var x StageSummary
		return x, row.Scan(&x.StageID, &x.Name, &x.Kind, &x.Count, &x.Value)
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, out)
}

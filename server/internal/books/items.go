package books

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

type Item struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	UnitPrice   int64     `json:"unit_price"`
	Taxable     bool      `json:"taxable"`
	Archived    bool      `json:"archived"`
	Created     time.Time `json:"created_at"`
}

func scanItem(row pgx.CollectableRow, total *int) (Item, error) {
	var i Item
	return i, row.Scan(&i.ID, &i.Name, &i.Description, &i.UnitPrice, &i.Taxable, &i.Archived, &i.Created, total)
}

const itemSelect = `select id, name, description, unit_price, taxable, archived, created_at, count(*) over() from items`

func (s *Service) ListItems(w http.ResponseWriter, r *http.Request) error {
	p := httpx.ParsePage(r)
	all := r.URL.Query().Get("archived") == "true"
	rows, err := s.Pool.Query(r.Context(), itemSelect+` where org_id = $1 and ($2 or not archived) and ($3 = '' or name ilike '%'||$3||'%')
		order by name limit $4 offset $5`, org.FromContext(r.Context()).OrgID, all, p.Q, p.Limit, p.Offset)
	if err != nil {
		return err
	}
	total := 0
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Item, error) { return scanItem(row, &total) })
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Item]{Items: items, Total: total})
}

type itemInput struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	UnitPrice   *int64  `json:"unit_price"`
	Taxable     *bool   `json:"taxable"`
	Archived    *bool   `json:"archived"`
}

func validateItem(in *itemInput, creating bool) error {
	v := httpx.V{}
	if creating || in.Name != nil {
		n := ""
		if in.Name != nil {
			n = strings.TrimSpace(*in.Name)
			in.Name = &n
		}
		v.Require("name", n, "Name the item")
	}
	if in.UnitPrice != nil {
		v.Check(*in.UnitPrice >= 0, "unit_price", "Price can't be negative")
	}
	return v.Err()
}

func (s *Service) getItem(r *http.Request, id string) (Item, error) {
	rows, err := s.Pool.Query(r.Context(), itemSelect+` where org_id = $1 and id::text = $2`, org.FromContext(r.Context()).OrgID, id)
	if err != nil {
		return Item{}, err
	}
	total := 0
	return pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Item, error) { return scanItem(row, &total) })
}

func (s *Service) CreateItem(w http.ResponseWriter, r *http.Request) error {
	var in itemInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := validateItem(&in, true); err != nil {
		return err
	}
	ctx := r.Context()
	var id string
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `insert into items(org_id, name, description, unit_price, taxable) values($1,$2,coalesce($3,''),coalesce($4::bigint,0),coalesce($5,true)) returning id`,
			org.FromContext(ctx).OrgID, *in.Name, in.Description, in.UnitPrice, in.Taxable).Scan(&id)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "create", "item", id, "Added item "+*in.Name)
	})
	if err != nil {
		return err
	}
	i, err := s.getItem(r, id)
	if err != nil {
		return err
	}
	return httpx.Created(w, i)
}

func (s *Service) UpdateItem(w http.ResponseWriter, r *http.Request) error {
	var in itemInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := validateItem(&in, false); err != nil {
		return err
	}
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update items set name = coalesce($3, name), description = coalesce($4, description), unit_price = coalesce($5, unit_price),
			taxable = coalesce($6, taxable), archived = coalesce($7, archived) where org_id = $1 and id::text = $2`,
			org.FromContext(ctx).OrgID, id, in.Name, in.Description, in.UnitPrice, in.Taxable, in.Archived)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound()
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "update", "item", id, "Updated item")
	})
	if err != nil {
		return err
	}
	i, err := s.getItem(r, id)
	if err != nil {
		return err
	}
	return httpx.OK(w, i)
}

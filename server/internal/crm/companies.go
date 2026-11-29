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

type Company struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Industry  string    `json:"industry"`
	Website   string    `json:"website"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	OwnerID   *string   `json:"owner_id"`
	OwnerName *string   `json:"owner_name"`
	Contacts  int       `json:"contacts"`
	OpenDeals int       `json:"open_deals"`
	Created   time.Time `json:"created_at"`
	Updated   time.Time `json:"updated_at"`
}

const companySelect = `select c.id, c.name, c.industry, c.website, c.email, c.phone, c.address, c.owner_id, u.name,
	(select count(*) from contacts x where x.company_id = c.id),
	(select count(*) from deals d join pipeline_stages st on st.id = d.stage_id where d.company_id = c.id and st.kind = 'open'),
	c.created_at, c.updated_at, count(*) over()
	from companies c left join users u on u.id = c.owner_id`

func scanCompany(row pgx.CollectableRow, total *int) (Company, error) {
	var c Company
	return c, row.Scan(&c.ID, &c.Name, &c.Industry, &c.Website, &c.Email, &c.Phone, &c.Address, &c.OwnerID, &c.OwnerName,
		&c.Contacts, &c.OpenDeals, &c.Created, &c.Updated, total)
}

func (s *Service) ListCompanies(w http.ResponseWriter, r *http.Request) error {
	p := httpx.ParsePage(r)
	orgID := org.FromContext(r.Context()).OrgID
	rows, err := s.Pool.Query(r.Context(), companySelect+` where c.org_id = $1 and ($2 = '' or c.name ilike '%'||$2||'%' or c.email ilike '%'||$2||'%')
		order by c.name limit $3 offset $4`, orgID, p.Q, p.Limit, p.Offset)
	if err != nil {
		return err
	}
	total := 0
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Company, error) { return scanCompany(row, &total) })
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Company]{Items: items, Total: total})
}

func (s *Service) getCompany(r *http.Request, id string) (Company, error) {
	rows, err := s.Pool.Query(r.Context(), companySelect+` where c.org_id = $1 and c.id::text = $2`, org.FromContext(r.Context()).OrgID, id)
	if err != nil {
		return Company{}, err
	}
	total := 0
	return pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Company, error) { return scanCompany(row, &total) })
}

func (s *Service) GetCompany(w http.ResponseWriter, r *http.Request) error {
	c, err := s.getCompany(r, chi.URLParam(r, "id"))
	if err != nil {
		return err
	}
	return httpx.OK(w, c)
}

type companyInput struct {
	Name     *string `json:"name"`
	Industry *string `json:"industry"`
	Website  *string `json:"website"`
	Email    *string `json:"email"`
	Phone    *string `json:"phone"`
	Address  *string `json:"address"`
	OwnerID  *string `json:"owner_id"`
}

func (s *Service) validateCompany(r *http.Request, in *companyInput, creating bool) error {
	v := httpx.V{}
	if creating || in.Name != nil {
		name := ""
		if in.Name != nil {
			name = strings.TrimSpace(*in.Name)
			in.Name = &name
		}
		v.Require("name", name, "Enter the company name")
	}
	if err := owned(r.Context(), s.Pool, org.FromContext(r.Context()).OrgID, "user", "owner_id", in.OwnerID, v); err != nil {
		return err
	}
	return v.Err()
}

func (s *Service) CreateCompany(w http.ResponseWriter, r *http.Request) error {
	var in companyInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := s.validateCompany(r, &in, true); err != nil {
		return err
	}
	ctx := r.Context()
	var id string
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `insert into companies(org_id, name, industry, website, email, phone, address, owner_id)
			values($1,$2,coalesce($3,''),coalesce($4,''),coalesce($5,''),coalesce($6,''),coalesce($7,''),$8) returning id`,
			org.FromContext(ctx).OrgID, *in.Name, in.Industry, in.Website, in.Email, in.Phone, in.Address, nullable(in.OwnerID)).Scan(&id)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "create", "company", id, "Created company "+*in.Name)
	})
	if err != nil {
		return err
	}
	c, err := s.getCompany(r, id)
	if err != nil {
		return err
	}
	return httpx.Created(w, c)
}

func (s *Service) UpdateCompany(w http.ResponseWriter, r *http.Request) error {
	var in companyInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := s.validateCompany(r, &in, false); err != nil {
		return err
	}
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update companies set name = coalesce($3, name), industry = coalesce($4, industry), website = coalesce($5, website),
			email = coalesce($6, email), phone = coalesce($7, phone), address = coalesce($8, address),
			owner_id = case when $9::boolean then $10::uuid else owner_id end, updated_at = now()
			where org_id = $1 and id::text = $2`,
			org.FromContext(ctx).OrgID, id, in.Name, in.Industry, in.Website, in.Email, in.Phone, in.Address, in.OwnerID != nil, nullable(in.OwnerID))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound()
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "update", "company", id, "Updated company")
	})
	if err != nil {
		return err
	}
	return s.GetCompany(w, r)
}

func (s *Service) DeleteCompany(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var name string
		err := tx.QueryRow(ctx, `delete from companies where org_id = $1 and id::text = $2 returning name`, org.FromContext(ctx).OrgID, id).Scan(&name)
		if db.IsForeignKey(err) {
			return httpx.Conflict("This company has quotes or invoices, so it can't be deleted")
		}
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "delete", "company", id, "Deleted company "+name)
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

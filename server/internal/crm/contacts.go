package crm

import (
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/Asmodeus8/oja/server/internal/audit"
	"github.com/Asmodeus8/oja/server/internal/db"
	"github.com/Asmodeus8/oja/server/internal/httpx"
	"github.com/Asmodeus8/oja/server/internal/org"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type Contact struct {
	ID          string    `json:"id"`
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	Email       string    `json:"email"`
	Phone       string    `json:"phone"`
	Title       string    `json:"title"`
	CompanyID   *string   `json:"company_id"`
	CompanyName *string   `json:"company_name"`
	OwnerID     *string   `json:"owner_id"`
	OwnerName   *string   `json:"owner_name"`
	Created     time.Time `json:"created_at"`
	Updated     time.Time `json:"updated_at"`
}

const contactSelect = `select c.id, c.first_name, c.last_name, c.email, c.phone, c.title, c.company_id, co.name, c.owner_id, u.name,
	c.created_at, c.updated_at, count(*) over()
	from contacts c left join companies co on co.id = c.company_id left join users u on u.id = c.owner_id`

func scanContact(row pgx.CollectableRow, total *int) (Contact, error) {
	var c Contact
	return c, row.Scan(&c.ID, &c.FirstName, &c.LastName, &c.Email, &c.Phone, &c.Title, &c.CompanyID, &c.CompanyName,
		&c.OwnerID, &c.OwnerName, &c.Created, &c.Updated, total)
}

func (s *Service) ListContacts(w http.ResponseWriter, r *http.Request) error {
	p := httpx.ParsePage(r)
	orgID := org.FromContext(r.Context()).OrgID
	company := r.URL.Query().Get("company_id")
	rows, err := s.Pool.Query(r.Context(), contactSelect+` where c.org_id = $1
		and ($2 = '' or (c.first_name || ' ' || c.last_name) ilike '%'||$2||'%' or c.email ilike '%'||$2||'%' or c.phone ilike '%'||$2||'%')
		and ($3 = '' or c.company_id::text = $3)
		order by c.first_name, c.last_name limit $4 offset $5`, orgID, p.Q, company, p.Limit, p.Offset)
	if err != nil {
		return err
	}
	total := 0
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Contact, error) { return scanContact(row, &total) })
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Contact]{Items: items, Total: total})
}

func (s *Service) getContact(r *http.Request, id string) (Contact, error) {
	rows, err := s.Pool.Query(r.Context(), contactSelect+` where c.org_id = $1 and c.id::text = $2`, org.FromContext(r.Context()).OrgID, id)
	if err != nil {
		return Contact{}, err
	}
	total := 0
	return pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Contact, error) { return scanContact(row, &total) })
}

func (s *Service) GetContact(w http.ResponseWriter, r *http.Request) error {
	c, err := s.getContact(r, chi.URLParam(r, "id"))
	if err != nil {
		return err
	}
	return httpx.OK(w, c)
}

type contactInput struct {
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	Email     *string `json:"email"`
	Phone     *string `json:"phone"`
	Title     *string `json:"title"`
	CompanyID *string `json:"company_id"`
	OwnerID   *string `json:"owner_id"`
}

func (s *Service) validateContact(r *http.Request, in *contactInput, creating bool) error {
	v := httpx.V{}
	if creating || in.FirstName != nil {
		name := ""
		if in.FirstName != nil {
			name = strings.TrimSpace(*in.FirstName)
			in.FirstName = &name
		}
		v.Require("first_name", name, "Enter a first name")
	}
	if in.Email != nil && *in.Email != "" {
		e := strings.ToLower(strings.TrimSpace(*in.Email))
		in.Email = &e
		_, err := mail.ParseAddress(e)
		v.Check(err == nil, "email", "Enter a valid email")
	}
	orgID := org.FromContext(r.Context()).OrgID
	if err := owned(r.Context(), s.Pool, orgID, "company", "company_id", in.CompanyID, v); err != nil {
		return err
	}
	if err := owned(r.Context(), s.Pool, orgID, "user", "owner_id", in.OwnerID, v); err != nil {
		return err
	}
	return v.Err()
}

func (s *Service) CreateContact(w http.ResponseWriter, r *http.Request) error {
	var in contactInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := s.validateContact(r, &in, true); err != nil {
		return err
	}
	ctx := r.Context()
	var id string
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `insert into contacts(org_id, first_name, last_name, email, phone, title, company_id, owner_id)
			values($1,$2,coalesce($3,''),coalesce($4,''),coalesce($5,''),coalesce($6,''),$7,$8) returning id`,
			org.FromContext(ctx).OrgID, *in.FirstName, in.LastName, in.Email, in.Phone, in.Title, nullable(in.CompanyID), nullable(in.OwnerID)).Scan(&id)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "create", "contact", id, "Created contact "+*in.FirstName)
	})
	if err != nil {
		return err
	}
	c, err := s.getContact(r, id)
	if err != nil {
		return err
	}
	return httpx.Created(w, c)
}

func (s *Service) UpdateContact(w http.ResponseWriter, r *http.Request) error {
	var in contactInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := s.validateContact(r, &in, false); err != nil {
		return err
	}
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update contacts set first_name = coalesce($3, first_name), last_name = coalesce($4, last_name),
			email = coalesce($5, email), phone = coalesce($6, phone), title = coalesce($7, title),
			company_id = case when $8::boolean then $9::uuid else company_id end,
			owner_id = case when $10::boolean then $11::uuid else owner_id end, updated_at = now()
			where org_id = $1 and id::text = $2`,
			org.FromContext(ctx).OrgID, id, in.FirstName, in.LastName, in.Email, in.Phone, in.Title,
			in.CompanyID != nil, nullable(in.CompanyID), in.OwnerID != nil, nullable(in.OwnerID))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound()
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "update", "contact", id, "Updated contact")
	})
	if err != nil {
		return err
	}
	return s.GetContact(w, r)
}

func (s *Service) DeleteContact(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var name string
		err := tx.QueryRow(ctx, `delete from contacts where org_id = $1 and id::text = $2 returning first_name`, org.FromContext(ctx).OrgID, id).Scan(&name)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "delete", "contact", id, "Deleted contact "+name)
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

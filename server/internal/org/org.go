package org

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/Asmodeus8/oja/server/internal/audit"
	"github.com/Asmodeus8/oja/server/internal/auth"
	"github.com/Asmodeus8/oja/server/internal/db"
	"github.com/Asmodeus8/oja/server/internal/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Role string

const (
	Owner  Role = "owner"
	Admin  Role = "admin"
	Member Role = "member"
)

func (r Role) rank() int {
	switch r {
	case Owner:
		return 3
	case Admin:
		return 2
	case Member:
		return 1
	}
	return 0
}

func (r Role) AtLeast(min Role) bool { return r.rank() >= min.rank() }

type ctxKey struct{}

type Scope struct {
	OrgID    string
	Role     Role
	Currency string
	VATRate  int
}

func FromContext(ctx context.Context) Scope {
	s, _ := ctx.Value(ctxKey{}).(Scope)
	return s
}

func Actor(ctx context.Context) audit.Actor {
	return audit.Actor{OrgID: FromContext(ctx).OrgID, UserID: auth.FromContext(ctx).ID}
}

func WithScope(ctx context.Context, s Scope) context.Context {
	return context.WithValue(ctx, ctxKey{}, s)
}

type Service struct {
	Pool *pgxpool.Pool
}

func (s *Service) Scope(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		orgID := chi.URLParam(r, "orgID")
		u := auth.FromContext(r.Context())
		var sc Scope
		var role string
		err := s.Pool.QueryRow(r.Context(), `select o.id, m.role, o.currency, o.vat_rate_bp from memberships m join orgs o on o.id = m.org_id
			where m.org_id::text = $1 and m.user_id = $2`, orgID, u.ID).Scan(&sc.OrgID, &role, &sc.Currency, &sc.VATRate)
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.Fail(w, r, httpx.NotFound())
			return
		}
		if err != nil {
			httpx.Fail(w, r, err)
			return
		}
		sc.Role = Role(role)
		next.ServeHTTP(w, r.WithContext(WithScope(r.Context(), sc)))
	})
}

func RequireRole(min Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !FromContext(r.Context()).Role.AtLeast(min) {
				httpx.Fail(w, r, httpx.Forbidden())
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

type Org struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Currency string    `json:"currency"`
	VATRate  int       `json:"vat_rate_bp"`
	Address  string    `json:"address"`
	Email    string    `json:"email"`
	Phone    string    `json:"phone"`
	Role     Role      `json:"role"`
	Created  time.Time `json:"created_at"`
}

func (s *Service) Get(w http.ResponseWriter, r *http.Request) error {
	sc := FromContext(r.Context())
	var o Org
	err := s.Pool.QueryRow(r.Context(), `select id, name, currency, vat_rate_bp, address, email, phone, created_at from orgs where id = $1`, sc.OrgID).
		Scan(&o.ID, &o.Name, &o.Currency, &o.VATRate, &o.Address, &o.Email, &o.Phone, &o.Created)
	if err != nil {
		return err
	}
	o.Role = sc.Role
	return httpx.OK(w, o)
}

type orgPatch struct {
	Name     *string `json:"name"`
	Currency *string `json:"currency"`
	VATRate  *int    `json:"vat_rate_bp"`
	Address  *string `json:"address"`
	Email    *string `json:"email"`
	Phone    *string `json:"phone"`
}

func (s *Service) Update(w http.ResponseWriter, r *http.Request) error {
	var in orgPatch
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	v := httpx.V{}
	if in.Name != nil {
		v.Require("name", *in.Name, "Name your organisation")
	}
	if in.Currency != nil {
		v.Check(len(*in.Currency) == 3, "currency", "Use a 3-letter currency code")
	}
	if in.VATRate != nil {
		v.Check(*in.VATRate >= 0 && *in.VATRate <= 10000, "vat_rate_bp", "VAT must be between 0% and 100%")
	}
	if err := v.Err(); err != nil {
		return err
	}
	sc := FromContext(r.Context())
	err := db.Tx(r.Context(), s.Pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `update orgs set name = coalesce($2, name), currency = coalesce(upper($3), currency),
			vat_rate_bp = coalesce($4, vat_rate_bp), address = coalesce($5, address), email = coalesce($6, email), phone = coalesce($7, phone) where id = $1`,
			sc.OrgID, in.Name, in.Currency, in.VATRate, in.Address, in.Email, in.Phone)
		if err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, Actor(r.Context()), "update", "org", sc.OrgID, "Updated organisation settings")
	})
	if err != nil {
		return err
	}
	return s.Get(w, r)
}

type MemberRow struct {
	UserID  string    `json:"user_id"`
	Name    string    `json:"name"`
	Email   string    `json:"email"`
	Role    Role      `json:"role"`
	Created time.Time `json:"joined_at"`
}

func (s *Service) Members(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.Pool.Query(r.Context(), `select u.id, u.name, u.email, m.role, m.created_at from memberships m join users u on u.id = m.user_id
		where m.org_id = $1 order by u.name`, FromContext(r.Context()).OrgID)
	if err != nil {
		return err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (MemberRow, error) {
		var m MemberRow
		return m, row.Scan(&m.UserID, &m.Name, &m.Email, &m.Role, &m.Created)
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[MemberRow]{Items: items, Total: len(items)})
}

type addMemberInput struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Role     Role   `json:"role"`
	Password string `json:"password"`
}

func (s *Service) AddMember(w http.ResponseWriter, r *http.Request) error {
	var in addMemberInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	sc := FromContext(r.Context())
	v := httpx.V{}
	_, mailErr := mail.ParseAddress(in.Email)
	v.Check(mailErr == nil, "email", "Enter a valid email")
	v.Check(in.Role == Admin || in.Role == Member, "role", "Choose admin or member")
	if err := v.Err(); err != nil {
		return err
	}
	if in.Role == Admin && sc.Role != Owner {
		return httpx.Forbidden()
	}
	err := db.Tx(r.Context(), s.Pool, func(tx pgx.Tx) error {
		var userID string
		err := tx.QueryRow(r.Context(), `select id from users where lower(email) = $1`, in.Email).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			v := httpx.V{}
			v.Require("name", in.Name, "New people need a name")
			v.Check(len(in.Password) >= 8, "password", "Set a starting password of at least 8 characters")
			if err := v.Err(); err != nil {
				return err
			}
			hash, err := auth.HashPassword(in.Password)
			if err != nil {
				return err
			}
			if err := tx.QueryRow(r.Context(), `insert into users(email, name, password_hash) values($1,$2,$3) returning id`, in.Email, strings.TrimSpace(in.Name), hash).Scan(&userID); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		_, err = tx.Exec(r.Context(), `insert into memberships(org_id, user_id, role) values($1,$2,$3)`, sc.OrgID, userID, in.Role)
		if db.IsUnique(err) {
			return httpx.Conflict("This person is already a member")
		}
		if err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, Actor(r.Context()), "create", "member", userID, "Added "+in.Email+" as "+string(in.Role))
	})
	if err != nil {
		return err
	}
	return s.Members(w, r)
}

func (s *Service) UpdateMember(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Role Role `json:"role"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	sc := FromContext(r.Context())
	if sc.Role != Owner {
		return httpx.Forbidden()
	}
	if in.Role != Owner && in.Role != Admin && in.Role != Member {
		return httpx.Invalid(map[string]string{"role": "Choose owner, admin or member"})
	}
	userID := chi.URLParam(r, "userID")
	err := db.Tx(r.Context(), s.Pool, func(tx pgx.Tx) error {
		if err := s.keepAnOwner(r.Context(), tx, sc.OrgID, userID, in.Role); err != nil {
			return err
		}
		tag, err := tx.Exec(r.Context(), `update memberships set role = $3 where org_id = $1 and user_id::text = $2`, sc.OrgID, userID, in.Role)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound()
		}
		return audit.Record(r.Context(), tx, Actor(r.Context()), "update", "member", userID, "Changed role to "+string(in.Role))
	})
	if err != nil {
		return err
	}
	return s.Members(w, r)
}

func (s *Service) RemoveMember(w http.ResponseWriter, r *http.Request) error {
	sc := FromContext(r.Context())
	userID := chi.URLParam(r, "userID")
	err := db.Tx(r.Context(), s.Pool, func(tx pgx.Tx) error {
		var role Role
		err := tx.QueryRow(r.Context(), `select role from memberships where org_id = $1 and user_id::text = $2`, sc.OrgID, userID).Scan(&role)
		if err != nil {
			return err
		}
		if role.AtLeast(Admin) && sc.Role != Owner {
			return httpx.Forbidden()
		}
		if err := s.keepAnOwner(r.Context(), tx, sc.OrgID, userID, Member); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `delete from memberships where org_id = $1 and user_id::text = $2`, sc.OrgID, userID); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, Actor(r.Context()), "delete", "member", userID, "Removed member")
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (s *Service) keepAnOwner(ctx context.Context, tx pgx.Tx, orgID, userID string, newRole Role) error {
	if newRole == Owner {
		return nil
	}
	var others int
	err := tx.QueryRow(ctx, `select count(*) from memberships where org_id = $1 and role = 'owner' and user_id::text <> $2`, orgID, userID).Scan(&others)
	if err != nil {
		return err
	}
	var isOwner bool
	if err := tx.QueryRow(ctx, `select exists(select 1 from memberships where org_id = $1 and user_id::text = $2 and role = 'owner')`, orgID, userID).Scan(&isOwner); err != nil {
		return err
	}
	if isOwner && others == 0 {
		return httpx.Conflict("An organisation needs at least one owner")
	}
	return nil
}

type AuditRow struct {
	ID       int64     `json:"id"`
	UserName *string   `json:"user_name"`
	Action   string    `json:"action"`
	Entity   string    `json:"entity"`
	EntityID *string   `json:"entity_id"`
	Summary  string    `json:"summary"`
	Created  time.Time `json:"created_at"`
}

func (s *Service) Audit(w http.ResponseWriter, r *http.Request) error {
	p := httpx.ParsePage(r)
	sc := FromContext(r.Context())
	entity := r.URL.Query().Get("entity")
	rows, err := s.Pool.Query(r.Context(), `select a.id, u.name, a.action, a.entity, a.entity_id::text, a.summary, a.created_at, count(*) over()
		from audit_events a left join users u on u.id = a.user_id
		where a.org_id = $1 and ($2 = '' or a.entity = $2) order by a.created_at desc, a.id desc limit $3 offset $4`, sc.OrgID, entity, p.Limit, p.Offset)
	if err != nil {
		return err
	}
	total := 0
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (AuditRow, error) {
		var a AuditRow
		return a, row.Scan(&a.ID, &a.UserName, &a.Action, &a.Entity, &a.EntityID, &a.Summary, &a.Created, &total)
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[AuditRow]{Items: items, Total: total})
}

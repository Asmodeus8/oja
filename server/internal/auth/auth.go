package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/Asmodeus8/oja/server/internal/db"
	"github.com/Asmodeus8/oja/server/internal/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	CookieName = "oja_session"
	sessionTTL = 30 * 24 * time.Hour
)

type ctxKey struct{}

type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

func FromContext(ctx context.Context) User {
	u, _ := ctx.Value(ctxKey{}).(User)
	return u
}

func WithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, ctxKey{}, u)
}

type Bootstrap func(ctx context.Context, tx pgx.Tx, orgID string) error

type Service struct {
	Pool         *pgxpool.Pool
	CookieSecure bool
	AllowSignup  bool
	Bootstrap    Bootstrap
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func (s *Service) CreateSession(ctx context.Context, q db.Q, userID string) (string, time.Time, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	expires := time.Now().Add(sessionTTL)
	_, err := q.Exec(ctx, `insert into sessions(token_hash, user_id, expires_at) values($1,$2,$3)`, hashToken(token), userID, expires)
	return token, expires, err
}

func (s *Service) setCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   s.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func tokenFrom(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	if c, err := r.Cookie(CookieName); err == nil {
		return c.Value
	}
	return ""
}

func (s *Service) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := tokenFrom(r)
		if token == "" {
			httpx.Fail(w, r, httpx.Unauthorized())
			return
		}
		var u User
		err := s.Pool.QueryRow(r.Context(), `select u.id, u.email, u.name from sessions s join users u on u.id = s.user_id
			where s.token_hash = $1 and s.expires_at > now()`, hashToken(token)).Scan(&u.ID, &u.Email, &u.Name)
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.Fail(w, r, httpx.Unauthorized())
			return
		}
		if err != nil {
			httpx.Fail(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), u)))
	})
}

type signupInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	OrgName  string `json:"org_name"`
}

func validEmail(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s
}

func (s *Service) Signup(w http.ResponseWriter, r *http.Request) error {
	if !s.AllowSignup {
		return httpx.Forbidden()
	}
	var in signupInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Name = strings.TrimSpace(in.Name)
	in.OrgName = strings.TrimSpace(in.OrgName)
	v := httpx.V{}
	v.Require("name", in.Name, "Enter your name")
	v.Check(validEmail(in.Email), "email", "Enter a valid email")
	v.Check(len(in.Password) >= 8, "password", "Use at least 8 characters")
	v.Require("org_name", in.OrgName, "Name your organisation")
	if err := v.Err(); err != nil {
		return err
	}
	hash, err := HashPassword(in.Password)
	if err != nil {
		return err
	}
	var token string
	var expires time.Time
	var userID, orgID string
	err = db.Tx(r.Context(), s.Pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(r.Context(), `insert into users(email, name, password_hash) values($1,$2,$3) returning id`, in.Email, in.Name, hash).Scan(&userID)
		if db.IsUnique(err) {
			return httpx.Invalid(map[string]string{"email": "An account with this email already exists"})
		}
		if err != nil {
			return err
		}
		if err := tx.QueryRow(r.Context(), `insert into orgs(name) values($1) returning id`, in.OrgName).Scan(&orgID); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `insert into memberships(org_id, user_id, role) values($1,$2,'owner')`, orgID, userID); err != nil {
			return err
		}
		if s.Bootstrap != nil {
			if err := s.Bootstrap(r.Context(), tx, orgID); err != nil {
				return err
			}
		}
		token, expires, err = s.CreateSession(r.Context(), tx, userID)
		return err
	})
	if err != nil {
		return err
	}
	s.setCookie(w, token, expires)
	return httpx.Created(w, map[string]any{"user": User{ID: userID, Email: in.Email, Name: in.Name}, "org_id": orgID})
}

type loginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Service) Login(w http.ResponseWriter, r *http.Request) error {
	var in loginInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	var u User
	var hash string
	err := s.Pool.QueryRow(r.Context(), `select id, email, name, password_hash from users where lower(email) = $1`, in.Email).Scan(&u.ID, &u.Email, &u.Name, &hash)
	wrong := &httpx.Error{Status: 401, Code: "invalid_credentials", Message: "Email or password is incorrect"}
	if errors.Is(err, pgx.ErrNoRows) {
		_, _ = CheckPassword(dummyHash, in.Password)
		return wrong
	}
	if err != nil {
		return err
	}
	ok, err := CheckPassword(hash, in.Password)
	if err != nil {
		return err
	}
	if !ok {
		return wrong
	}
	token, expires, err := s.CreateSession(r.Context(), s.Pool, u.ID)
	if err != nil {
		return err
	}
	s.setCookie(w, token, expires)
	return httpx.OK(w, map[string]any{"user": u})
}

var dummyHash, _ = HashPassword("timing-equaliser")

func (s *Service) Logout(w http.ResponseWriter, r *http.Request) error {
	if token := tokenFrom(r); token != "" {
		if _, err := s.Pool.Exec(r.Context(), `delete from sessions where token_hash = $1`, hashToken(token)); err != nil {
			return err
		}
	}
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: s.CookieSecure, SameSite: http.SameSiteLaxMode})
	return httpx.NoContent(w)
}

type orgSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

func (s *Service) Me(w http.ResponseWriter, r *http.Request) error {
	u := FromContext(r.Context())
	rows, err := s.Pool.Query(r.Context(), `select o.id, o.name, m.role from memberships m join orgs o on o.id = m.org_id
		where m.user_id = $1 order by o.created_at`, u.ID)
	if err != nil {
		return err
	}
	orgs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (orgSummary, error) {
		var o orgSummary
		return o, row.Scan(&o.ID, &o.Name, &o.Role)
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, map[string]any{"user": u, "orgs": orgs})
}

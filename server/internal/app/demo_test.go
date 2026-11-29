package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Asmodeus8/oja/server/internal/config"
	"github.com/Asmodeus8/oja/server/internal/seed"
)

func TestDemoReset(t *testing.T) {
	pool, _ := setup(t)
	ctx := context.Background()
	h := router(config.Config{AllowSignup: true, DemoMode: true, ResetToken: "s3cret"}, pool, true)
	if err := seed.Demo(ctx, pool, h); err != nil {
		t.Fatal(err)
	}
	owner, orgID := login(t, h, seed.DemoEmail, seed.DemoPassword)
	owner.call("POST", "/api/orgs/"+orgID+"/crm/companies", map[string]any{"name": "Visitor Scribble Ltd"})
	visitor := &session{t: t, h: h}
	if code, _ := visitor.call("POST", "/api/auth/signup", map[string]any{"name": "V", "email": "visitor@example.com", "password": "password123", "org_name": "Visitor Org"}); code != 201 {
		t.Fatal("visitor signup failed")
	}

	reset := func(token string) int {
		req := httptest.NewRequest("POST", "/api/demo/reset", nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := reset(""); code != http.StatusUnauthorized {
		t.Fatalf("reset without token: %d", code)
	}
	if code := reset("wrong"); code != http.StatusUnauthorized {
		t.Fatalf("reset with wrong token: %d", code)
	}
	if code := reset("s3cret"); code != http.StatusOK {
		t.Fatalf("reset: %d", code)
	}

	var scribbles, visitors, companies, orgs int
	if err := pool.QueryRow(ctx, `select (select count(*) from companies where name = 'Visitor Scribble Ltd'), (select count(*) from users where email = 'visitor@example.com'),
		(select count(*) from companies), (select count(*) from orgs)`).Scan(&scribbles, &visitors, &companies, &orgs); err != nil {
		t.Fatal(err)
	}
	if scribbles != 0 || visitors != 0 || companies != 10 || orgs != 1 {
		t.Fatalf("after reset: scribbles=%d visitors=%d companies=%d orgs=%d", scribbles, visitors, companies, orgs)
	}
	if code, _ := (&session{t: t, h: h}).call("POST", "/api/auth/login", map[string]any{"email": seed.DemoEmail, "password": seed.DemoPassword}); code != 200 {
		t.Fatalf("demo login after reset: %d", code)
	}
	if code, _ := owner.call("GET", "/api/me", nil); code != 401 {
		t.Fatalf("old session should be gone after reset, got %d", code)
	}

	plain := Router(config.Config{DemoMode: true}, pool)
	rec := httptest.NewRecorder()
	plain.ServeHTTP(rec, httptest.NewRequest("POST", "/api/demo/reset", nil))
	if rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("reset route exists without a token: %d", rec.Code)
	}
}

package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/Asmodeus8/oja/server/internal/auth"
	"github.com/Asmodeus8/oja/server/internal/config"
	"github.com/Asmodeus8/oja/server/internal/db"
	"github.com/Asmodeus8/oja/server/internal/seed"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setup(t *testing.T) (*pgxpool.Pool, http.Handler) {
	url := os.Getenv("OJA_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("OJA_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `drop schema public cascade; create schema public`); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool, Router(config.Config{AllowSignup: true}, pool)
}

type session struct {
	t      *testing.T
	h      http.Handler
	cookie string
}

func (s *session) call(method, path string, body any) (int, map[string]any) {
	s.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	if s.cookie != "" {
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: s.cookie})
	}
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.CookieName && c.Value != "" {
			s.cookie = c.Value
		}
	}
	out := map[string]any{}
	json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func login(t *testing.T, h http.Handler, email, password string) (*session, string) {
	s := &session{t: t, h: h}
	code, _ := s.call("POST", "/api/auth/login", map[string]any{"email": email, "password": password})
	if code != 200 {
		t.Fatalf("login %s: %d", email, code)
	}
	_, me := s.call("GET", "/api/me", nil)
	orgs := me["orgs"].([]any)
	return s, orgs[0].(map[string]any)["id"].(string)
}

func TestDemoBooksBalance(t *testing.T) {
	pool, h := setup(t)
	ctx := context.Background()
	if err := seed.Demo(ctx, pool, h); err != nil {
		t.Fatal(err)
	}
	var dr, cr int64
	if err := pool.QueryRow(ctx, `select sum(debit), sum(credit) from journal_lines`).Scan(&dr, &cr); err != nil {
		t.Fatal(err)
	}
	if dr != cr || dr == 0 {
		t.Fatalf("ledger debits %d credits %d", dr, cr)
	}
	s, orgID := login(t, h, seed.DemoEmail, seed.DemoPassword)
	base := "/api/orgs/" + orgID
	code, bs := s.call("GET", base+"/books/reports/balance-sheet", nil)
	if code != 200 || bs["balanced"] != true {
		t.Fatalf("balance sheet %d %v", code, bs)
	}
	var receivable int64
	if err := pool.QueryRow(ctx, `select coalesce(sum(total - amount_paid), 0) from documents where kind = 'invoice' and status in ('sent','partial')`).Scan(&receivable); err != nil {
		t.Fatal(err)
	}
	var arBalance int64
	if err := pool.QueryRow(ctx, `select sum(l.debit - l.credit) from journal_lines l join ledger_accounts a on a.id = l.account_id where a.system_key = 'receivables'`).Scan(&arBalance); err != nil {
		t.Fatal(err)
	}
	if receivable != arBalance {
		t.Fatalf("open invoices %d but receivables ledger %d", receivable, arBalance)
	}
	code, pnl := s.call("GET", base+"/books/reports/profit-and-loss?from=2000-01-01&to=2100-01-01", nil)
	if code != 200 || pnl["total_income"].(float64) <= 0 {
		t.Fatalf("pnl %d %v", code, pnl)
	}
}

func TestInvoiceLifecycle(t *testing.T) {
	_, h := setup(t)
	s := &session{t: t, h: h}
	code, out := s.call("POST", "/api/auth/signup", map[string]any{"name": "Ada", "email": "ada@example.com", "password": "password123", "org_name": "Ada Ltd"})
	if code != 201 {
		t.Fatalf("signup %d %v", code, out)
	}
	base := "/api/orgs/" + out["org_id"].(string)
	_, co := s.call("POST", base+"/crm/companies", map[string]any{"name": "Buyer Co"})
	code, inv := s.call("POST", base+"/books/invoices", map[string]any{
		"company_id": co["id"], "lines": []any{map[string]any{"description": "Panels", "quantity": 2, "unit_price": 100000, "taxable": true}},
	})
	if code != 201 || inv["total"].(float64) != 215000 || inv["status"] != "draft" {
		t.Fatalf("create invoice %d %v", code, inv)
	}
	id := inv["id"].(string)
	if code, _ := s.call("POST", base+"/books/invoices/"+id+"/payments", map[string]any{"amount": 1000}); code != 409 {
		t.Fatalf("payment on draft should conflict, got %d", code)
	}
	if code, _ := s.call("POST", base+"/books/invoices/"+id+"/send", nil); code != 200 {
		t.Fatalf("send %d", code)
	}
	if code, _ := s.call("PATCH", base+"/books/invoices/"+id, map[string]any{"notes": "x"}); code != 409 {
		t.Fatalf("editing a sent invoice should conflict, got %d", code)
	}
	if code, _ := s.call("POST", base+"/books/invoices/"+id+"/payments", map[string]any{"amount": 300000}); code != 422 {
		t.Fatalf("overpayment should be rejected, got %d", code)
	}
	code, paid := s.call("POST", base+"/books/invoices/"+id+"/payments", map[string]any{"amount": 15000})
	if code != 201 || paid["status"] != "partial" || paid["balance"].(float64) != 200000 {
		t.Fatalf("partial payment %d %v", code, paid)
	}
	code, paid = s.call("POST", base+"/books/invoices/"+id+"/payments", map[string]any{"amount": 200000, "method": "cash"})
	if code != 201 || paid["status"] != "paid" {
		t.Fatalf("final payment %d %v", code, paid)
	}
	if code, _ := s.call("POST", base+"/books/invoices/"+id+"/void", nil); code != 409 {
		t.Fatalf("voiding a paid invoice should conflict, got %d", code)
	}
	_, bs := s.call("GET", base+"/books/reports/balance-sheet", nil)
	if bs["balanced"] != true || bs["total_assets"].(float64) != 215000 {
		t.Fatalf("balance sheet after payments %v", bs)
	}
}

func TestTenantIsolationAndRoles(t *testing.T) {
	pool, h := setup(t)
	if err := seed.Demo(context.Background(), pool, h); err != nil {
		t.Fatal(err)
	}
	owner, demoOrg := login(t, h, seed.DemoEmail, seed.DemoPassword)
	outsider := &session{t: t, h: h}
	code, out := outsider.call("POST", "/api/auth/signup", map[string]any{"name": "Eve", "email": "eve@example.com", "password": "password123", "org_name": "Eve Ltd"})
	if code != 201 {
		t.Fatal(code)
	}
	if code, _ := outsider.call("GET", "/api/orgs/"+demoOrg+"/crm/companies", nil); code != 404 {
		t.Fatalf("outsider reached another org: %d", code)
	}
	_, companies := owner.call("GET", "/api/orgs/"+demoOrg+"/crm/companies?limit=1", nil)
	foreign := companies["items"].([]any)[0].(map[string]any)["id"].(string)
	code, resp := outsider.call("POST", "/api/orgs/"+out["org_id"].(string)+"/crm/contacts", map[string]any{"first_name": "X", "company_id": foreign})
	if code != 422 {
		t.Fatalf("linking a foreign company should fail validation, got %d %v", code, resp)
	}
	member, _ := login(t, h, "amaka@oja.dev", seed.DemoPassword)
	if code, _ := member.call("GET", "/api/orgs/"+demoOrg+"/audit", nil); code != 403 {
		t.Fatalf("member read audit log: %d", code)
	}
	if code, _ := member.call("PATCH", "/api/orgs/"+demoOrg+"/", map[string]any{"name": "Hijacked"}); code != 403 {
		t.Fatalf("member changed org settings: %d", code)
	}
	if code, _ := owner.call("GET", "/api/orgs/"+demoOrg+"/audit", nil); code != 200 {
		t.Fatalf("owner audit: %d", code)
	}
	if code, _ := (&session{t: t, h: h}).call("GET", "/api/me", nil); code != 401 {
		t.Fatalf("anonymous /me: %d", code)
	}
}

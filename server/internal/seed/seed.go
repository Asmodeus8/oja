package seed

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/Asmodeus8/oja/server/internal/auth"
	"github.com/Asmodeus8/oja/server/internal/books"
	"github.com/Asmodeus8/oja/server/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	DemoEmail    = "demo@oja.dev"
	DemoPassword = "oja-demo-2026"
)

type client struct {
	h      http.Handler
	cookie string
	base   string
}

func (c *client) do(method, path string, body, out any) error {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return err
		}
	}
	req := httptest.NewRequest(method, c.base+path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if c.cookie != "" {
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: c.cookie})
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	if rec.Code >= 300 {
		return fmt.Errorf("%s %s: %d %s", method, path, rec.Code, rec.Body.String())
	}
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == auth.CookieName && ck.Value != "" {
			c.cookie = ck.Value
		}
	}
	if out != nil && rec.Body.Len() > 0 {
		return json.Unmarshal(rec.Body.Bytes(), out)
	}
	return nil
}

type idOnly struct {
	ID string `json:"id"`
}

func naira(n int64) int64 { return n * 100 }

func day(t time.Time) string { return t.Format(time.DateOnly) }

func Demo(ctx context.Context, pool *pgxpool.Pool, h http.Handler) error {
	var exists bool
	if err := pool.QueryRow(ctx, `select exists(select 1 from users where lower(email) = $1)`, DemoEmail).Scan(&exists); err != nil {
		return err
	}
	if exists {
		slog.Info("demo data already present")
		return nil
	}
	c := &client{h: h}
	var signup struct {
		OrgID string `json:"org_id"`
	}
	if err := c.do("POST", "/api/auth/signup", map[string]any{
		"name": "Tolu Adeyemi", "email": DemoEmail, "password": DemoPassword, "org_name": "Adeyemi Solar & Power Ltd",
	}, &signup); err != nil {
		return err
	}
	c.base = "/api/orgs/" + signup.OrgID
	if err := c.do("PATCH", "/", map[string]any{
		"address": "14 Admiralty Way, Lekki Phase 1, Lagos", "email": "accounts@adeyemisolar.example", "phone": "+234 800 000 0000",
	}, nil); err != nil {
		return err
	}
	members := []map[string]any{
		{"email": "chidi@oja.dev", "name": "Chidi Okeke", "role": "admin", "password": DemoPassword},
		{"email": "amaka@oja.dev", "name": "Amaka Nwosu", "role": "member", "password": DemoPassword},
		{"email": "bayo@oja.dev", "name": "Bayo Lawal", "role": "member", "password": DemoPassword},
	}
	for _, m := range members {
		if err := c.do("POST", "/members", m, nil); err != nil {
			return err
		}
	}
	var team struct {
		Items []teamMember `json:"items"`
	}
	if err := c.do("GET", "/members", nil, &team); err != nil {
		return err
	}
	owners := []string{}
	for _, m := range team.Items {
		owners = append(owners, m.UserID)
	}

	now := time.Now().UTC()
	if err := openingBalance(ctx, pool, signup.OrgID, now.AddDate(0, -6, 0)); err != nil {
		return err
	}

	companies := []map[string]any{
		{"name": "Palmview Estates", "industry": "Real estate", "email": "facilities@palmview.example", "phone": "+234 801 000 1001", "address": "Lekki, Lagos"},
		{"name": "Ikeja Medicare Clinic", "industry": "Healthcare", "email": "admin@ikejamedicare.example", "phone": "+234 802 000 1002", "address": "Ikeja, Lagos"},
		{"name": "Yaba Founders Hub", "industry": "Coworking", "email": "ops@yabahub.example", "phone": "+234 803 000 1003", "address": "Yaba, Lagos"},
		{"name": "Ajah Fresh Foods", "industry": "Retail", "email": "store@ajahfresh.example", "phone": "+234 804 000 1004", "address": "Ajah, Lagos"},
		{"name": "Surulere Grammar School", "industry": "Education", "email": "bursar@surulere-grammar.example", "phone": "+234 805 000 1005", "address": "Surulere, Lagos"},
		{"name": "Island Smile Dental", "industry": "Healthcare", "email": "hello@islandsmile.example", "phone": "+234 806 000 1006", "address": "Victoria Island, Lagos"},
		{"name": "Ogba Cold Rooms", "industry": "Logistics", "email": "plant@ogbacold.example", "phone": "+234 807 000 1007", "address": "Ogba, Lagos"},
		{"name": "Oluyole Poultry Farms", "industry": "Agriculture", "email": "farm@oluyole.example", "phone": "+234 808 000 1008", "address": "Ibadan, Oyo"},
		{"name": "Ake Heritage Hotel", "industry": "Hospitality", "email": "gm@akeheritage.example", "phone": "+234 809 000 1009", "address": "Abeokuta, Ogun"},
		{"name": "Magodo Residents Association", "industry": "Residential", "email": "exco@magodo-ra.example", "phone": "+234 810 000 1010", "address": "Magodo, Lagos"},
	}
	people := [][3]string{
		{"Funke", "Balogun", "Facility Manager"}, {"Emeka", "Obi", "Medical Director"}, {"Zainab", "Bello", "Operations Lead"},
		{"Segun", "Akande", "Store Owner"}, {"Ngozi", "Eze", "Bursar"}, {"Kunle", "Ajayi", "Practice Manager"},
		{"Ibrahim", "Musa", "Plant Engineer"}, {"Bisi", "Ogunleye", "Farm Manager"}, {"Tunde", "Fashola", "General Manager"},
		{"Adaeze", "Okafor", "Exco Chair"},
	}
	companyIDs := make([]string, len(companies))
	contactIDs := make([]string, len(companies))
	for i, co := range companies {
		co["owner_id"] = owners[i%len(owners)]
		var out idOnly
		if err := c.do("POST", "/crm/companies", co, &out); err != nil {
			return err
		}
		companyIDs[i] = out.ID
		p := people[i]
		var ct idOnly
		if err := c.do("POST", "/crm/contacts", map[string]any{
			"first_name": p[0], "last_name": p[1], "title": p[2], "company_id": out.ID,
			"email": lower(p[0]) + "@" + domain(co["email"].(string)),
			"phone": fmt.Sprintf("+234 81%d 555 01%02d", i%10, i), "owner_id": owners[i%len(owners)],
		}, &ct); err != nil {
			return err
		}
		contactIDs[i] = ct.ID
	}

	itemDefs := []map[string]any{
		{"name": "5kVA hybrid inverter", "description": "Pure sine wave hybrid inverter with MPPT", "unit_price": naira(1_450_000)},
		{"name": "10kWh lithium battery", "description": "LiFePO4 wall-mount battery, 6000 cycles", "unit_price": naira(3_200_000)},
		{"name": "550W mono solar panel", "description": "Tier 1 monocrystalline PV module", "unit_price": naira(185_000)},
		{"name": "Installation labour", "description": "Per technician day", "unit_price": naira(120_000)},
		{"name": "Site survey and load audit", "description": "On-site energy audit with report", "unit_price": naira(75_000)},
		{"name": "Annual maintenance plan", "description": "Quarterly visits and remote monitoring", "unit_price": naira(240_000), "taxable": false},
	}
	itemIDs := make([]string, len(itemDefs))
	for i, it := range itemDefs {
		var out idOnly
		if err := c.do("POST", "/books/items", it, &out); err != nil {
			return err
		}
		itemIDs[i] = out.ID
	}

	var stages struct {
		Items []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	if err := c.do("GET", "/crm/stages", nil, &stages); err != nil {
		return err
	}
	stage := map[string]string{}
	for _, s := range stages.Items {
		stage[s.Name] = s.ID
	}
	deals := []struct {
		title   string
		amount  int64
		stage   string
		company int
		days    int
	}{
		{"Clinic backup power, 20kVA", 18_500_000, "Negotiation", 1, 12},
		{"Hub rooftop solar, phase 2", 9_800_000, "Proposal sent", 2, 20},
		{"Cold room hybrid system", 24_000_000, "Site survey", 6, 35},
		{"School solar for labs", 7_200_000, "Qualified", 4, 45},
		{"Estate street lighting", 5_600_000, "New lead", 0, 60},
		{"Poultry farm borehole pump", 3_900_000, "Proposal sent", 7, 18},
		{"Hotel kitchen inverter", 6_400_000, "Qualified", 8, 40},
		{"Dental suite UPS upgrade", 2_750_000, "Won", 5, -10},
		{"Retail store 10kVA system", 8_300_000, "Won", 3, -25},
		{"Residents' gatehouse solar", 1_850_000, "Lost", 9, -30},
		{"Estate clubhouse battery bank", 12_600_000, "Negotiation", 0, 9},
		{"Medicare annual maintenance", 960_000, "New lead", 1, 30},
	}
	dealIDs := make([]string, len(deals))
	for i, d := range deals {
		var out idOnly
		if err := c.do("POST", "/crm/deals", map[string]any{
			"title": d.title, "amount": naira(d.amount), "stage_id": stage[d.stage], "company_id": companyIDs[d.company],
			"contact_id": contactIDs[d.company], "owner_id": owners[i%len(owners)], "expected_close": day(now.AddDate(0, 0, d.days)),
		}, &out); err != nil {
			return err
		}
		dealIDs[i] = out.ID
	}

	acts := []struct {
		kind, subject string
		deal          int
		hours         int
		done          bool
	}{
		{"call", "Confirm generator runtime hours", 0, -30, false},
		{"meeting", "Board presentation of the proposal", 0, 50, false},
		{"task", "Send revised BOQ with lithium option", 1, 3, false},
		{"call", "Follow up on proposal feedback", 1, -50, false},
		{"meeting", "Site survey at Ogba plant", 2, 26, false},
		{"task", "Prepare load profile from meter photos", 2, -4, true},
		{"call", "Intro call with the bursar", 3, 70, false},
		{"note", "Prefers installation during mid-term break", 3, 0, true},
		{"task", "Quote pump controller and panels", 5, 5, false},
		{"meeting", "Kitchen walk-through with GM", 6, 120, false},
		{"call", "Negotiate payment plan", 10, 2, false},
		{"task", "Collect site photos from Bayo", 10, -20, false},
	}
	for i, a := range acts {
		body := map[string]any{"kind": a.kind, "subject": a.subject, "deal_id": dealIDs[a.deal], "company_id": companyIDs[deals[a.deal].company],
			"owner_id": owners[i%len(owners)]}
		if a.kind != "note" {
			body["due_at"] = now.Add(time.Duration(a.hours) * time.Hour).Format(time.RFC3339)
		}
		if a.done {
			body["done"] = true
		}
		if err := c.do("POST", "/crm/activities", body, nil); err != nil {
			return err
		}
	}

	var accounts struct {
		Items []struct {
			ID   string `json:"id"`
			Code string `json:"code"`
		} `json:"items"`
	}
	if err := c.do("GET", "/books/accounts", nil, &accounts); err != nil {
		return err
	}
	acct := map[string]string{}
	for _, a := range accounts.Items {
		acct[a.Code] = a.ID
	}

	line := func(item int, qty float64) map[string]any {
		return map[string]any{"item_id": itemIDs[item], "quantity": qty, "unit_price": itemDefs[item]["unit_price"], "description": ""}
	}
	type inv struct {
		company int
		month   int
		dayOf   int
		lines   []map[string]any
		pay     float64
	}
	invoices := []inv{
		{0, 5, 4, []map[string]any{line(4, 1)}, 1},
		{1, 5, 12, []map[string]any{line(0, 2), line(1, 2), line(3, 4)}, 1},
		{3, 4, 8, []map[string]any{line(0, 1), line(2, 8), line(3, 3)}, 1},
		{5, 4, 21, []map[string]any{line(0, 1), line(1, 1), line(3, 2)}, 1},
		{2, 3, 6, []map[string]any{line(2, 16), line(3, 5)}, 1},
		{8, 3, 19, []map[string]any{line(4, 1), line(5, 1)}, 1},
		{6, 2, 3, []map[string]any{line(0, 3), line(1, 4), line(3, 6)}, 0.6},
		{9, 2, 17, []map[string]any{line(2, 6), line(3, 2)}, 1},
		{4, 1, 10, []map[string]any{line(0, 1), line(2, 4), line(3, 2)}, 0},
		{7, 1, 24, []map[string]any{line(0, 1), line(1, 1), line(2, 6), line(3, 3)}, 0.5},
		{1, 0, 2, []map[string]any{line(5, 1)}, 1},
		{3, 0, 5, []map[string]any{line(1, 1), line(3, 1)}, 0},
	}
	for _, iv := range invoices {
		issue := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -iv.month, iv.dayOf-1)
		if issue.After(now) {
			issue = now.AddDate(0, 0, -1)
		}
		var doc struct {
			ID    string `json:"id"`
			Total int64  `json:"total"`
		}
		if err := c.do("POST", "/books/invoices", map[string]any{
			"company_id": companyIDs[iv.company], "contact_id": contactIDs[iv.company], "issue_date": day(issue), "due_date": day(issue.AddDate(0, 0, 14)),
			"notes": "Thank you for choosing clean, reliable power.", "lines": iv.lines,
		}, &doc); err != nil {
			return err
		}
		if err := c.do("POST", "/books/invoices/"+doc.ID+"/send", nil, nil); err != nil {
			return err
		}
		if iv.pay > 0 {
			amount := int64(float64(doc.Total) * iv.pay)
			paid := issue.AddDate(0, 0, 9)
			if paid.After(now) {
				paid = now
			}
			if err := c.do("POST", "/books/invoices/"+doc.ID+"/payments", map[string]any{
				"amount": amount, "date": day(paid), "method": "bank_transfer", "reference": fmt.Sprintf("TRF%08d", amount%100000000),
			}, nil); err != nil {
				return err
			}
		}
	}

	quotes := []struct {
		company int
		deal    int
		lines   []map[string]any
		action  string
	}{
		{1, 0, []map[string]any{line(0, 4), line(1, 4), line(2, 12), line(3, 8)}, "send"},
		{2, 1, []map[string]any{line(2, 24), line(0, 2), line(3, 6)}, "send"},
		{7, 5, []map[string]any{line(0, 1), line(2, 8), line(3, 2)}, "accept"},
		{0, 10, []map[string]any{line(1, 3), line(0, 2), line(3, 4)}, ""},
	}
	for _, q := range quotes {
		var doc idOnly
		if err := c.do("POST", "/books/quotes", map[string]any{
			"company_id": companyIDs[q.company], "contact_id": contactIDs[q.company], "deal_id": dealIDs[q.deal], "issue_date": day(now.AddDate(0, 0, -6)),
			"notes": "Valid for 30 days. Prices include supply, installation and commissioning.", "lines": q.lines,
		}, &doc); err != nil {
			return err
		}
		if q.action != "" {
			if err := c.do("POST", "/books/quotes/"+doc.ID+"/"+q.action, nil, nil); err != nil {
				return err
			}
		}
	}

	monthly := []struct {
		vendor, desc, code string
		amount             int64
	}{
		{"Admiralty Properties", "Office and warehouse rent", "6100", 650_000},
		{"Payroll", "Technician and office salaries", "6200", 2_400_000},
		{"Total Energies Lekki", "Diesel for van and backup generator", "6300", 180_000},
		{"GIG Logistics", "Panel and battery deliveries", "6400", 95_000},
		{"Google Workspace", "Email and documents", "6500", 42_000},
	}
	for m := 5; m >= 0; m-- {
		base := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -m, 0)
		for j, e := range monthly {
			d := base.AddDate(0, 0, 2+j*5)
			if d.After(now) {
				continue
			}
			amt := e.amount + int64((m*7+j*3)%5)*int64(e.amount/40)
			if err := c.do("POST", "/books/expenses", map[string]any{
				"vendor": e.vendor, "description": e.desc, "amount": naira(amt), "expense_account_id": acct[e.code], "date": day(d),
			}, nil); err != nil {
				return err
			}
		}
	}
	if err := c.do("POST", "/books/expenses", map[string]any{
		"vendor": "Instagram Ads", "description": "Harmattan solar campaign", "amount": naira(150_000), "expense_account_id": acct["6600"], "date": day(now.AddDate(0, 0, -3)),
	}, nil); err != nil {
		return err
	}
	if err := demoProjects(c, now, owners, companyIDs, dealIDs); err != nil {
		return err
	}
	if err := demoDesk(ctx, pool, c, owners, companyIDs, contactIDs); err != nil {
		return err
	}
	if err := demoPeople(ctx, pool, c, signup.OrgID, now, team.Items); err != nil {
		return err
	}
	slog.Info("demo data created", "email", DemoEmail)
	return nil
}

func openingBalance(ctx context.Context, pool *pgxpool.Pool, orgID string, date time.Time) error {
	return db.Tx(ctx, pool, func(tx pgx.Tx) error {
		var bank, equity string
		if err := tx.QueryRow(ctx, `select id from ledger_accounts where org_id = $1 and system_key = 'bank'`, orgID).Scan(&bank); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `select id from ledger_accounts where org_id = $1 and system_key = 'equity'`, orgID).Scan(&equity); err != nil {
			return err
		}
		_, err := books.Post(ctx, tx, books.Entry{OrgID: orgID, Date: date, Memo: "Owner's capital", Source: "opening",
			Lines: []books.Line{{AccountID: bank, Debit: naira(25_000_000)}, {AccountID: equity, Credit: naira(25_000_000)}}})
		return err
	})
}

func lower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

func domain(email string) string {
	for i, c := range email {
		if c == '@' {
			return email[i+1:]
		}
	}
	return email
}

func Reset(ctx context.Context, pool *pgxpool.Pool, h http.Handler) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `select pg_advisory_lock(7316002)`); err != nil {
		return err
	}
	defer conn.Exec(context.Background(), `select pg_advisory_unlock(7316002)`)
	var tables string
	if err := conn.QueryRow(ctx, `select coalesce(string_agg(quote_ident(tablename), ', '), '') from pg_tables
		where schemaname = 'public' and tablename <> 'schema_migrations'`).Scan(&tables); err != nil {
		return err
	}
	if tables != "" {
		if _, err := conn.Exec(ctx, `truncate `+tables+` restart identity cascade`); err != nil {
			return err
		}
	}
	return Demo(ctx, pool, h)
}

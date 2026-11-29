package books

import (
	"context"
	"fmt"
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

type DocLine struct {
	ID          string  `json:"id"`
	ItemID      *string `json:"item_id"`
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   int64   `json:"unit_price"`
	Taxable     bool    `json:"taxable"`
	Amount      int64   `json:"amount"`
}

type Payment struct {
	ID          string     `json:"id"`
	Amount      int64      `json:"amount"`
	Date        httpx.Date `json:"date"`
	Method      string     `json:"method"`
	Reference   string     `json:"reference"`
	AccountID   string     `json:"deposit_account_id"`
	AccountName string     `json:"deposit_account_name"`
	Created     time.Time  `json:"created_at"`
}

type Document struct {
	ID          string      `json:"id"`
	Kind        string      `json:"kind"`
	Number      string      `json:"number"`
	Status      string      `json:"status"`
	Overdue     bool        `json:"overdue"`
	CompanyID   string      `json:"company_id"`
	CompanyName string      `json:"company_name"`
	ContactID   *string     `json:"contact_id"`
	ContactName *string     `json:"contact_name"`
	DealID      *string     `json:"deal_id"`
	QuoteID     *string     `json:"quote_id"`
	IssueDate   httpx.Date  `json:"issue_date"`
	DueDate     *httpx.Date `json:"due_date"`
	Notes       string      `json:"notes"`
	Subtotal    int64       `json:"subtotal"`
	Tax         int64       `json:"tax"`
	Total       int64       `json:"total"`
	AmountPaid  int64       `json:"amount_paid"`
	Balance     int64       `json:"balance"`
	Created     time.Time   `json:"created_at"`
	Updated     time.Time   `json:"updated_at"`
	Lines       []DocLine   `json:"lines,omitempty"`
	Payments    []Payment   `json:"payments,omitempty"`
}

const docSelect = `select d.id, d.kind, d.number, d.status, d.company_id, co.name, d.contact_id, nullif(trim(ct.first_name || ' ' || ct.last_name), ''),
	d.deal_id, d.quote_id, d.issue_date, d.due_date, d.notes, d.subtotal, d.tax, d.total, d.amount_paid, d.created_at, d.updated_at, count(*) over()
	from documents d join companies co on co.id = d.company_id left join contacts ct on ct.id = d.contact_id`

func scanDoc(row pgx.CollectableRow, total *int) (Document, error) {
	var d Document
	var issue time.Time
	var due *time.Time
	err := row.Scan(&d.ID, &d.Kind, &d.Number, &d.Status, &d.CompanyID, &d.CompanyName, &d.ContactID, &d.ContactName, &d.DealID, &d.QuoteID,
		&issue, &due, &d.Notes, &d.Subtotal, &d.Tax, &d.Total, &d.AmountPaid, &d.Created, &d.Updated, total)
	d.IssueDate = httpx.Date{Time: issue}
	if due != nil {
		d.DueDate = &httpx.Date{Time: *due}
	}
	d.Balance = d.Total - d.AmountPaid
	today := time.Now().Truncate(24 * time.Hour)
	d.Overdue = d.Kind == "invoice" && (d.Status == "sent" || d.Status == "partial") && due != nil && due.Before(today) && d.Balance > 0
	return d, err
}

func kindParam(r *http.Request) (string, error) {
	switch k := chi.URLParam(r, "kind"); k {
	case "quotes":
		return "quote", nil
	case "invoices":
		return "invoice", nil
	}
	return "", httpx.NotFound()
}

func (s *Service) ListDocuments(w http.ResponseWriter, r *http.Request) error {
	kind, err := kindParam(r)
	if err != nil {
		return err
	}
	p := httpx.ParsePage(r)
	q := r.URL.Query()
	status := q.Get("status")
	rows, err := s.Pool.Query(r.Context(), docSelect+` where d.org_id = $1 and d.kind = $2
		and ($3 = '' or d.number ilike '%'||$3||'%' or co.name ilike '%'||$3||'%')
		and ($4 = '' or ($4 = 'overdue' and d.status in ('sent','partial') and d.due_date < current_date) or d.status = $4)
		and ($5 = '' or d.company_id::text = $5) and ($6 = '' or d.deal_id::text = $6)
		order by d.issue_date desc, d.number desc limit $7 offset $8`,
		org.FromContext(r.Context()).OrgID, kind, p.Q, status, q.Get("company_id"), q.Get("deal_id"), p.Limit, p.Offset)
	if err != nil {
		return err
	}
	total := 0
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Document, error) { return scanDoc(row, &total) })
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Document]{Items: items, Total: total})
}

func (s *Service) loadDocument(ctx context.Context, q db.Q, orgID, kind, id string) (Document, error) {
	rows, err := q.Query(ctx, docSelect+` where d.org_id = $1 and d.kind = $2 and d.id::text = $3`, orgID, kind, id)
	if err != nil {
		return Document{}, err
	}
	total := 0
	d, err := pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Document, error) { return scanDoc(row, &total) })
	if err != nil {
		return d, err
	}
	lrows, err := q.Query(ctx, `select id, item_id, description, quantity_x100, unit_price, taxable, amount from document_lines where document_id = $1 order by position`, d.ID)
	if err != nil {
		return d, err
	}
	d.Lines, err = pgx.CollectRows(lrows, func(row pgx.CollectableRow) (DocLine, error) {
		var l DocLine
		var qx int64
		err := row.Scan(&l.ID, &l.ItemID, &l.Description, &qx, &l.UnitPrice, &l.Taxable, &l.Amount)
		l.Quantity = float64(qx) / 100
		return l, err
	})
	if err != nil {
		return d, err
	}
	prows, err := q.Query(ctx, `select p.id, p.amount, p.date, p.method, p.reference, p.deposit_account_id, a.name, p.created_at
		from payments p join ledger_accounts a on a.id = p.deposit_account_id where p.document_id = $1 order by p.date, p.created_at`, d.ID)
	if err != nil {
		return d, err
	}
	d.Payments, err = pgx.CollectRows(prows, func(row pgx.CollectableRow) (Payment, error) {
		var p Payment
		var date time.Time
		err := row.Scan(&p.ID, &p.Amount, &date, &p.Method, &p.Reference, &p.AccountID, &p.AccountName, &p.Created)
		p.Date = httpx.Date{Time: date}
		return p, err
	})
	return d, err
}

func (s *Service) GetDocument(w http.ResponseWriter, r *http.Request) error {
	kind, err := kindParam(r)
	if err != nil {
		return err
	}
	d, err := s.loadDocument(r.Context(), s.Pool, org.FromContext(r.Context()).OrgID, kind, chi.URLParam(r, "id"))
	if err != nil {
		return err
	}
	return httpx.OK(w, d)
}

type lineInput struct {
	ItemID      *string `json:"item_id"`
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   int64   `json:"unit_price"`
	Taxable     *bool   `json:"taxable"`
}

type docInput struct {
	CompanyID *string     `json:"company_id"`
	ContactID *string     `json:"contact_id"`
	DealID    *string     `json:"deal_id"`
	IssueDate *httpx.Date `json:"issue_date"`
	DueDate   *httpx.Date `json:"due_date"`
	Notes     *string     `json:"notes"`
	Lines     []lineInput `json:"lines"`
}

func (s *Service) validateDoc(ctx context.Context, orgID string, in *docInput, creating bool) error {
	v := httpx.V{}
	if creating {
		v.Check(in.CompanyID != nil && *in.CompanyID != "", "company_id", "Choose a customer")
	}
	checks := []struct {
		table, field string
		id           *string
	}{{"companies", "company_id", in.CompanyID}, {"contacts", "contact_id", in.ContactID}, {"deals", "deal_id", in.DealID}}
	for _, c := range checks {
		if c.id == nil || *c.id == "" {
			continue
		}
		var ok bool
		if err := s.Pool.QueryRow(ctx, `select exists(select 1 from `+c.table+` where org_id = $1 and id::text = $2)`, orgID, *c.id).Scan(&ok); err != nil {
			return err
		}
		v.Check(ok, c.field, "Pick a valid record")
	}
	if creating || in.Lines != nil {
		v.Check(len(in.Lines) > 0, "lines", "Add at least one line")
	}
	for i := range in.Lines {
		l := &in.Lines[i]
		l.Description = strings.TrimSpace(l.Description)
		key := fmt.Sprintf("lines.%d", i)
		if l.ItemID != nil && *l.ItemID != "" {
			var name, desc string
			var price int64
			var taxable bool
			err := s.Pool.QueryRow(ctx, `select name, description, unit_price, taxable from items where org_id = $1 and id::text = $2`, orgID, *l.ItemID).
				Scan(&name, &desc, &price, &taxable)
			if err != nil {
				v[key] = "Pick a valid item"
				continue
			}
			if l.Description == "" {
				l.Description = name
			}
			if l.Taxable == nil {
				l.Taxable = &taxable
			}
		}
		v.Check(l.Description != "", key, "Describe this line")
		v.Check(QuantityX100(l.Quantity) > 0, key, "Quantity must be more than zero")
		v.Check(l.UnitPrice >= 0, key, "Price can't be negative")
	}
	if in.IssueDate != nil && in.DueDate != nil && !in.DueDate.IsZero() {
		v.Check(!in.DueDate.Before(in.IssueDate.Time), "due_date", "Due date can't be before the issue date")
	}
	return v.Err()
}

func writeLines(ctx context.Context, tx pgx.Tx, docID string, lines []lineInput, vatBP int) (Totals, error) {
	calcs := make([]LineCalc, len(lines))
	for i, l := range lines {
		taxable := true
		if l.Taxable != nil {
			taxable = *l.Taxable
		}
		calcs[i] = LineCalc{QuantityX100: QuantityX100(l.Quantity), UnitPrice: l.UnitPrice, Taxable: taxable}
	}
	t := ComputeTotals(calcs, vatBP)
	if _, err := tx.Exec(ctx, `delete from document_lines where document_id = $1`, docID); err != nil {
		return t, err
	}
	for i, l := range lines {
		var item any
		if l.ItemID != nil && *l.ItemID != "" {
			item = *l.ItemID
		}
		if _, err := tx.Exec(ctx, `insert into document_lines(document_id, item_id, description, quantity_x100, unit_price, taxable, amount, position)
			values($1,$2,$3,$4,$5,$6,$7,$8)`, docID, item, l.Description, calcs[i].QuantityX100, l.UnitPrice, calcs[i].Taxable, t.Amounts[i], i); err != nil {
			return t, err
		}
	}
	_, err := tx.Exec(ctx, `update documents set subtotal = $2, tax = $3, total = $4, updated_at = now() where id = $1`, docID, t.Subtotal, t.Tax, t.Total)
	return t, err
}

func prefix(kind string) string {
	if kind == "quote" {
		return "QT"
	}
	return "INV"
}

func nullable(s *string) any {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}

func dateOr(d *httpx.Date, fallback time.Time) time.Time {
	if d == nil || d.IsZero() {
		return fallback
	}
	return d.Time
}

func (s *Service) createDoc(ctx context.Context, tx pgx.Tx, sc org.Scope, userID, kind string, in docInput, quoteID any) (string, string, error) {
	n, err := db.NextNumber(ctx, tx, sc.OrgID, kind)
	if err != nil {
		return "", "", err
	}
	number := fmt.Sprintf("%s-%05d", prefix(kind), n)
	issue := dateOr(in.IssueDate, time.Now())
	var due any
	if in.DueDate != nil && !in.DueDate.IsZero() {
		due = in.DueDate.Time
	} else if kind == "invoice" {
		due = issue.AddDate(0, 0, 14)
	} else {
		due = issue.AddDate(0, 0, 30)
	}
	notes := ""
	if in.Notes != nil {
		notes = *in.Notes
	}
	var id string
	err = tx.QueryRow(ctx, `insert into documents(org_id, kind, number, status, company_id, contact_id, deal_id, quote_id, issue_date, due_date, notes, created_by)
		values($1,$2,$3,'draft',$4,$5,$6,$7,$8,$9,$10,$11) returning id`,
		sc.OrgID, kind, number, *in.CompanyID, nullable(in.ContactID), nullable(in.DealID), quoteID, issue, due, notes, userID).Scan(&id)
	if err != nil {
		return "", "", err
	}
	if _, err := writeLines(ctx, tx, id, in.Lines, sc.VATRate); err != nil {
		return "", "", err
	}
	return id, number, nil
}

func (s *Service) CreateDocument(w http.ResponseWriter, r *http.Request) error {
	kind, err := kindParam(r)
	if err != nil {
		return err
	}
	var in docInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	sc := org.FromContext(ctx)
	if err := s.validateDoc(ctx, sc.OrgID, &in, true); err != nil {
		return err
	}
	var id string
	err = db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var number string
		var err error
		id, number, err = s.createDoc(ctx, tx, sc, org.Actor(ctx).UserID, kind, in, nil)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "create", kind, id, "Created "+kind+" "+number)
	})
	if err != nil {
		return err
	}
	d, err := s.loadDocument(ctx, s.Pool, sc.OrgID, kind, id)
	if err != nil {
		return err
	}
	return httpx.Created(w, d)
}

func lockDoc(ctx context.Context, tx pgx.Tx, orgID, kind, id string) (Document, error) {
	var d Document
	var issue time.Time
	err := tx.QueryRow(ctx, `select id, number, status, company_id, total, amount_paid, issue_date from documents where org_id = $1 and kind = $2 and id::text = $3 for update`,
		orgID, kind, id).Scan(&d.ID, &d.Number, &d.Status, &d.CompanyID, &d.Total, &d.AmountPaid, &issue)
	d.IssueDate = httpx.Date{Time: issue}
	d.Kind = kind
	return d, err
}

func (s *Service) UpdateDocument(w http.ResponseWriter, r *http.Request) error {
	kind, err := kindParam(r)
	if err != nil {
		return err
	}
	var in docInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	sc := org.FromContext(ctx)
	id := chi.URLParam(r, "id")
	if err := s.validateDoc(ctx, sc.OrgID, &in, false); err != nil {
		return err
	}
	err = db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		d, err := lockDoc(ctx, tx, sc.OrgID, kind, id)
		if err != nil {
			return err
		}
		if d.Status != "draft" {
			return httpx.Conflict("Only drafts can be edited")
		}
		var issue, due any
		if in.IssueDate != nil && !in.IssueDate.IsZero() {
			issue = in.IssueDate.Time
		}
		if in.DueDate != nil && !in.DueDate.IsZero() {
			due = in.DueDate.Time
		}
		_, err = tx.Exec(ctx, `update documents set company_id = coalesce($2::uuid, company_id),
			contact_id = case when $3::boolean then $4::uuid else contact_id end,
			deal_id = case when $5::boolean then $6::uuid else deal_id end,
			issue_date = coalesce($7::date, issue_date), due_date = coalesce($8::date, due_date), notes = coalesce($9, notes), updated_at = now()
			where id = $1`, d.ID, nullable(in.CompanyID), in.ContactID != nil, nullable(in.ContactID), in.DealID != nil, nullable(in.DealID), issue, due, in.Notes)
		if err != nil {
			return err
		}
		if in.Lines != nil {
			if _, err := writeLines(ctx, tx, d.ID, in.Lines, sc.VATRate); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "update", kind, d.ID, "Edited "+d.Number)
	})
	if err != nil {
		return err
	}
	return s.GetDocument(w, r)
}

func (s *Service) DeleteDocument(w http.ResponseWriter, r *http.Request) error {
	kind, err := kindParam(r)
	if err != nil {
		return err
	}
	ctx := r.Context()
	sc := org.FromContext(ctx)
	err = db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		d, err := lockDoc(ctx, tx, sc.OrgID, kind, chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		if d.Status != "draft" {
			return httpx.Conflict("Only drafts can be deleted. Void an invoice instead")
		}
		if _, err := tx.Exec(ctx, `delete from documents where id = $1`, d.ID); err != nil {
			return err
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "delete", kind, d.ID, "Deleted draft "+d.Number)
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

var transitions = map[string]map[string][]string{
	"quote": {
		"send":    {"draft"},
		"accept":  {"draft", "sent"},
		"decline": {"draft", "sent"},
	},
	"invoice": {
		"send": {"draft"},
		"void": {"draft", "sent"},
	},
}

var resulting = map[string]string{"send": "sent", "accept": "accepted", "decline": "declined", "void": "void"}

func allowed(list []string, status string) bool {
	for _, s := range list {
		if s == status {
			return true
		}
	}
	return false
}

func (s *Service) Transition(w http.ResponseWriter, r *http.Request) error {
	kind, err := kindParam(r)
	if err != nil {
		return err
	}
	action := chi.URLParam(r, "action")
	from, ok := transitions[kind][action]
	if !ok {
		return httpx.NotFound()
	}
	ctx := r.Context()
	sc := org.FromContext(ctx)
	actor := org.Actor(ctx)
	err = db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		d, err := lockDoc(ctx, tx, sc.OrgID, kind, chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		if !allowed(from, d.Status) {
			return httpx.Conflict(fmt.Sprintf("A %s %s can't be marked %s", d.Status, kind, resulting[action]))
		}
		if kind == "invoice" && action == "void" && d.AmountPaid > 0 {
			return httpx.Conflict("Remove the payments on this invoice before voiding it")
		}
		if kind == "invoice" && action == "send" {
			if err := postInvoice(ctx, tx, sc.OrgID, actor.UserID, d); err != nil {
				return err
			}
		}
		if kind == "invoice" && action == "void" && d.Status == "sent" {
			if err := Reverse(ctx, tx, sc.OrgID, actor.UserID, d.ID, "Void "+d.Number, time.Now()); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `update documents set status = $2, updated_at = now() where id = $1`, d.ID, resulting[action]); err != nil {
			return err
		}
		return audit.Record(ctx, tx, actor, action, kind, d.ID, fmt.Sprintf("Marked %s %s", d.Number, resulting[action]))
	})
	if err != nil {
		return err
	}
	return s.GetDocument(w, r)
}

func postInvoice(ctx context.Context, tx pgx.Tx, orgID, userID string, d Document) error {
	var subtotal, tax, total int64
	if err := tx.QueryRow(ctx, `select subtotal, tax, total from documents where id = $1`, d.ID).Scan(&subtotal, &tax, &total); err != nil {
		return err
	}
	if total == 0 {
		return httpx.Conflict("This invoice has nothing to bill")
	}
	ar, err := systemAccount(ctx, tx, orgID, "receivables")
	if err != nil {
		return err
	}
	sales, err := systemAccount(ctx, tx, orgID, "sales")
	if err != nil {
		return err
	}
	vat, err := systemAccount(ctx, tx, orgID, "vat_payable")
	if err != nil {
		return err
	}
	_, err = Post(ctx, tx, Entry{OrgID: orgID, UserID: userID, Date: d.IssueDate.Time, Memo: "Invoice " + d.Number, Source: "invoice", SourceID: d.ID,
		Lines: []Line{{AccountID: ar, Debit: total}, {AccountID: sales, Credit: subtotal}, {AccountID: vat, Credit: tax}}})
	return err
}

func (s *Service) ConvertQuote(w http.ResponseWriter, r *http.Request) error {
	if k, _ := kindParam(r); k != "quote" {
		return httpx.NotFound()
	}
	ctx := r.Context()
	sc := org.FromContext(ctx)
	actor := org.Actor(ctx)
	var invoiceID string
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		q, err := lockDoc(ctx, tx, sc.OrgID, "quote", chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		if !allowed([]string{"draft", "sent", "accepted"}, q.Status) {
			return httpx.Conflict("This quote can't be converted")
		}
		full, err := s.loadDocument(ctx, tx, sc.OrgID, "quote", q.ID)
		if err != nil {
			return err
		}
		in := docInput{CompanyID: &full.CompanyID, ContactID: full.ContactID, DealID: full.DealID, Notes: &full.Notes}
		for _, l := range full.Lines {
			taxable := l.Taxable
			in.Lines = append(in.Lines, lineInput{ItemID: l.ItemID, Description: l.Description, Quantity: l.Quantity, UnitPrice: l.UnitPrice, Taxable: &taxable})
		}
		var number string
		invoiceID, number, err = s.createDoc(ctx, tx, sc, actor.UserID, "invoice", in, q.ID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update documents set status = 'converted', updated_at = now() where id = $1`, q.ID); err != nil {
			return err
		}
		return audit.Record(ctx, tx, actor, "convert", "quote", q.ID, "Converted "+q.Number+" to "+number)
	})
	if err != nil {
		return err
	}
	d, err := s.loadDocument(ctx, s.Pool, sc.OrgID, "invoice", invoiceID)
	if err != nil {
		return err
	}
	return httpx.Created(w, d)
}

type paymentInput struct {
	Amount    int64       `json:"amount"`
	Date      *httpx.Date `json:"date"`
	Method    string      `json:"method"`
	Reference string      `json:"reference"`
	AccountID string      `json:"deposit_account_id"`
}

func (s *Service) RecordPayment(w http.ResponseWriter, r *http.Request) error {
	if k, _ := kindParam(r); k != "invoice" {
		return httpx.NotFound()
	}
	var in paymentInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	sc := org.FromContext(ctx)
	actor := org.Actor(ctx)
	if in.Method == "" {
		in.Method = "bank_transfer"
	}
	v := httpx.V{}
	v.Check(in.Amount > 0, "amount", "Enter an amount")
	v.Check(allowed([]string{"bank_transfer", "cash", "card", "pos", "other"}, in.Method), "method", "Choose a payment method")
	if in.AccountID == "" {
		key := "bank"
		if in.Method == "cash" {
			key = "cash"
		}
		id, err := systemAccount(ctx, s.Pool, sc.OrgID, key)
		if err != nil {
			return err
		}
		in.AccountID = id
	}
	ok, err := accountOfType(ctx, s.Pool, sc.OrgID, in.AccountID, "asset")
	if err != nil {
		return err
	}
	v.Check(ok, "deposit_account_id", "Pick a cash or bank account")
	if err := v.Err(); err != nil {
		return err
	}
	date := dateOr(in.Date, time.Now())
	err = db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		d, err := lockDoc(ctx, tx, sc.OrgID, "invoice", chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		if d.Status != "sent" && d.Status != "partial" {
			return httpx.Conflict("Send the invoice before recording payments")
		}
		balance := d.Total - d.AmountPaid
		if in.Amount > balance {
			return httpx.Invalid(map[string]string{"amount": "That's more than the balance due"})
		}
		ar, err := systemAccount(ctx, tx, sc.OrgID, "receivables")
		if err != nil {
			return err
		}
		var pid string
		if err := tx.QueryRow(ctx, `insert into payments(org_id, document_id, amount, date, method, reference, deposit_account_id, created_by)
			values($1,$2,$3,$4,$5,$6,$7,$8) returning id`, sc.OrgID, d.ID, in.Amount, date, in.Method, strings.TrimSpace(in.Reference), in.AccountID, actor.UserID).Scan(&pid); err != nil {
			return err
		}
		if _, err := Post(ctx, tx, Entry{OrgID: sc.OrgID, UserID: actor.UserID, Date: date, Memo: "Payment for " + d.Number, Source: "payment", SourceID: pid,
			Lines: []Line{{AccountID: in.AccountID, Debit: in.Amount}, {AccountID: ar, Credit: in.Amount}}}); err != nil {
			return err
		}
		status := "partial"
		if in.Amount == balance {
			status = "paid"
		}
		if _, err := tx.Exec(ctx, `update documents set amount_paid = amount_paid + $2, status = $3, updated_at = now() where id = $1`, d.ID, in.Amount, status); err != nil {
			return err
		}
		return audit.Record(ctx, tx, actor, "payment", "invoice", d.ID, fmt.Sprintf("Recorded payment of %d on %s", in.Amount, d.Number))
	})
	if err != nil {
		return err
	}
	d, err := s.loadDocument(ctx, s.Pool, sc.OrgID, "invoice", chi.URLParam(r, "id"))
	if err != nil {
		return err
	}
	return httpx.Created(w, d)
}

func (s *Service) DeletePayment(w http.ResponseWriter, r *http.Request) error {
	if k, _ := kindParam(r); k != "invoice" {
		return httpx.NotFound()
	}
	ctx := r.Context()
	sc := org.FromContext(ctx)
	actor := org.Actor(ctx)
	invoiceID := chi.URLParam(r, "id")
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		d, err := lockDoc(ctx, tx, sc.OrgID, "invoice", invoiceID)
		if err != nil {
			return err
		}
		var pid string
		var amount int64
		err = tx.QueryRow(ctx, `delete from payments where id::text = $1 and document_id = $2 returning id, amount`, chi.URLParam(r, "paymentID"), d.ID).Scan(&pid, &amount)
		if err != nil {
			return err
		}
		if err := Reverse(ctx, tx, sc.OrgID, actor.UserID, pid, "Removed payment on "+d.Number, time.Now()); err != nil {
			return err
		}
		status := "sent"
		if d.AmountPaid-amount > 0 {
			status = "partial"
		}
		if _, err := tx.Exec(ctx, `update documents set amount_paid = amount_paid - $2, status = $3, updated_at = now() where id = $1`, d.ID, amount, status); err != nil {
			return err
		}
		return audit.Record(ctx, tx, actor, "delete", "payment", pid, "Removed payment on "+d.Number)
	})
	if err != nil {
		return err
	}
	return s.GetDocument(w, r)
}

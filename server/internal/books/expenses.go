package books

import (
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

type Expense struct {
	ID              string     `json:"id"`
	Date            httpx.Date `json:"date"`
	Vendor          string     `json:"vendor"`
	Description     string     `json:"description"`
	Amount          int64      `json:"amount"`
	ExpenseAccount  string     `json:"expense_account_id"`
	ExpenseName     string     `json:"expense_account_name"`
	PaidFromAccount string     `json:"paid_from_account_id"`
	PaidFromName    string     `json:"paid_from_account_name"`
	Created         time.Time  `json:"created_at"`
}

const expenseSelect = `select e.id, e.date, e.vendor, e.description, e.amount, e.expense_account_id, ea.name, e.paid_from_account_id, pa.name, e.created_at, count(*) over()
	from expenses e join ledger_accounts ea on ea.id = e.expense_account_id join ledger_accounts pa on pa.id = e.paid_from_account_id`

func scanExpense(row pgx.CollectableRow, total *int) (Expense, error) {
	var e Expense
	var d time.Time
	err := row.Scan(&e.ID, &d, &e.Vendor, &e.Description, &e.Amount, &e.ExpenseAccount, &e.ExpenseName, &e.PaidFromAccount, &e.PaidFromName, &e.Created, total)
	e.Date = httpx.Date{Time: d}
	return e, err
}

func (s *Service) ListExpenses(w http.ResponseWriter, r *http.Request) error {
	p := httpx.ParsePage(r)
	rows, err := s.Pool.Query(r.Context(), expenseSelect+` where e.org_id = $1 and ($2 = '' or e.vendor ilike '%'||$2||'%' or e.description ilike '%'||$2||'%')
		and ($3 = '' or e.expense_account_id::text = $3) order by e.date desc, e.created_at desc limit $4 offset $5`,
		org.FromContext(r.Context()).OrgID, p.Q, r.URL.Query().Get("account_id"), p.Limit, p.Offset)
	if err != nil {
		return err
	}
	total := 0
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Expense, error) { return scanExpense(row, &total) })
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Expense]{Items: items, Total: total})
}

type expenseInput struct {
	Date            *httpx.Date `json:"date"`
	Vendor          string      `json:"vendor"`
	Description     string      `json:"description"`
	Amount          int64       `json:"amount"`
	ExpenseAccount  string      `json:"expense_account_id"`
	PaidFromAccount string      `json:"paid_from_account_id"`
}

func (s *Service) CreateExpense(w http.ResponseWriter, r *http.Request) error {
	var in expenseInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	sc := org.FromContext(ctx)
	actor := org.Actor(ctx)
	in.Vendor = strings.TrimSpace(in.Vendor)
	if in.PaidFromAccount == "" {
		id, err := systemAccount(ctx, s.Pool, sc.OrgID, "bank")
		if err != nil {
			return err
		}
		in.PaidFromAccount = id
	}
	v := httpx.V{}
	v.Require("vendor", in.Vendor, "Who was paid?")
	v.Check(in.Amount > 0, "amount", "Enter an amount")
	isExpense, err := accountOfType(ctx, s.Pool, sc.OrgID, in.ExpenseAccount, "expense")
	if err != nil {
		return err
	}
	v.Check(isExpense, "expense_account_id", "Pick an expense category")
	isAsset, err := accountOfType(ctx, s.Pool, sc.OrgID, in.PaidFromAccount, "asset")
	if err != nil {
		return err
	}
	v.Check(isAsset, "paid_from_account_id", "Pick a cash or bank account")
	if err := v.Err(); err != nil {
		return err
	}
	date := dateOr(in.Date, time.Now())
	var id string
	err = db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `insert into expenses(org_id, date, vendor, description, amount, expense_account_id, paid_from_account_id, created_by)
			values($1,$2,$3,$4,$5,$6,$7,$8) returning id`, sc.OrgID, date, in.Vendor, strings.TrimSpace(in.Description), in.Amount,
			in.ExpenseAccount, in.PaidFromAccount, actor.UserID).Scan(&id); err != nil {
			return err
		}
		if _, err := Post(ctx, tx, Entry{OrgID: sc.OrgID, UserID: actor.UserID, Date: date, Memo: "Expense: " + in.Vendor, Source: "expense", SourceID: id,
			Lines: []Line{{AccountID: in.ExpenseAccount, Debit: in.Amount}, {AccountID: in.PaidFromAccount, Credit: in.Amount}}}); err != nil {
			return err
		}
		return audit.Record(ctx, tx, actor, "create", "expense", id, fmt.Sprintf("Recorded expense %d to %s", in.Amount, in.Vendor))
	})
	if err != nil {
		return err
	}
	rows, err := s.Pool.Query(ctx, expenseSelect+` where e.id = $1`, id)
	if err != nil {
		return err
	}
	total := 0
	e, err := pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Expense, error) { return scanExpense(row, &total) })
	if err != nil {
		return err
	}
	return httpx.Created(w, e)
}

func (s *Service) DeleteExpense(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	sc := org.FromContext(ctx)
	actor := org.Actor(ctx)
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var id, vendor string
		if err := tx.QueryRow(ctx, `delete from expenses where org_id = $1 and id::text = $2 returning id, vendor`, sc.OrgID, chi.URLParam(r, "id")).Scan(&id, &vendor); err != nil {
			return err
		}
		if err := Reverse(ctx, tx, sc.OrgID, actor.UserID, id, "Removed expense: "+vendor, time.Now()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, actor, "delete", "expense", id, "Removed expense to "+vendor)
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

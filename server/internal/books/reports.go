package books

import (
	"net/http"
	"strings"
	"time"

	"github.com/Asmodeus8/oja/server/internal/audit"
	"github.com/Asmodeus8/oja/server/internal/db"
	"github.com/Asmodeus8/oja/server/internal/httpx"
	"github.com/Asmodeus8/oja/server/internal/org"
	"github.com/jackc/pgx/v5"
)

type Account struct {
	ID        string  `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Type      string  `json:"type"`
	SystemKey *string `json:"system_key"`
	Balance   int64   `json:"balance"`
}

func normalBalance(typ string, debit, credit int64) int64 {
	if typ == "asset" || typ == "expense" {
		return debit - credit
	}
	return credit - debit
}

func (s *Service) accountBalances(r *http.Request, asOf time.Time) ([]Account, error) {
	rows, err := s.Pool.Query(r.Context(), `select a.id, a.code, a.name, a.type, a.system_key,
		coalesce(sum(l.debit) filter (where e.date <= $2), 0), coalesce(sum(l.credit) filter (where e.date <= $2), 0)
		from ledger_accounts a left join journal_lines l on l.account_id = a.id left join journal_entries e on e.id = l.entry_id
		where a.org_id = $1 group by a.id order by a.code`, org.FromContext(r.Context()).OrgID, asOf)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Account, error) {
		var a Account
		var dr, cr int64
		err := row.Scan(&a.ID, &a.Code, &a.Name, &a.Type, &a.SystemKey, &dr, &cr)
		a.Balance = normalBalance(a.Type, dr, cr)
		return a, err
	})
}

func (s *Service) ListAccounts(w http.ResponseWriter, r *http.Request) error {
	items, err := s.accountBalances(r, time.Now().AddDate(100, 0, 0))
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[Account]{Items: items, Total: len(items)})
}

func (s *Service) CreateAccount(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Code string `json:"code"`
		Name string `json:"name"`
		Type string `json:"type"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Code, in.Name = strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	v := httpx.V{}
	v.Require("code", in.Code, "Give the account a code")
	v.Require("name", in.Name, "Name the account")
	v.Check(allowed([]string{"asset", "liability", "equity", "income", "expense"}, in.Type), "type", "Choose an account type")
	if err := v.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	err := db.Tx(ctx, s.Pool, func(tx pgx.Tx) error {
		var id string
		err := tx.QueryRow(ctx, `insert into ledger_accounts(org_id, code, name, type) values($1,$2,$3,$4) returning id`, org.FromContext(ctx).OrgID, in.Code, in.Name, in.Type).Scan(&id)
		if db.IsUnique(err) {
			return httpx.Invalid(map[string]string{"code": "That code is already used"})
		}
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, org.Actor(ctx), "create", "account", id, "Added account "+in.Code+" "+in.Name)
	})
	if err != nil {
		return err
	}
	return s.ListAccounts(w, r)
}

type JournalLine struct {
	AccountID   string `json:"account_id"`
	AccountCode string `json:"account_code"`
	AccountName string `json:"account_name"`
	Debit       int64  `json:"debit"`
	Credit      int64  `json:"credit"`
}

type JournalEntry struct {
	ID       string        `json:"id"`
	Date     httpx.Date    `json:"date"`
	Memo     string        `json:"memo"`
	Source   string        `json:"source"`
	SourceID *string       `json:"source_id"`
	Created  time.Time     `json:"created_at"`
	Lines    []JournalLine `json:"lines"`
}

func (s *Service) Journal(w http.ResponseWriter, r *http.Request) error {
	p := httpx.ParsePage(r)
	orgID := org.FromContext(r.Context()).OrgID
	rows, err := s.Pool.Query(r.Context(), `select id, date, memo, source, source_id::text, created_at, count(*) over() from journal_entries
		where org_id = $1 and ($2 = '' or memo ilike '%'||$2||'%') order by date desc, created_at desc limit $3 offset $4`, orgID, p.Q, p.Limit, p.Offset)
	if err != nil {
		return err
	}
	total := 0
	entries, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (JournalEntry, error) {
		var e JournalEntry
		var d time.Time
		err := row.Scan(&e.ID, &d, &e.Memo, &e.Source, &e.SourceID, &e.Created, &total)
		e.Date = httpx.Date{Time: d}
		return e, err
	})
	if err != nil {
		return err
	}
	ids := make([]string, len(entries))
	index := map[string]int{}
	for i, e := range entries {
		ids[i] = e.ID
		index[e.ID] = i
		entries[i].Lines = []JournalLine{}
	}
	lrows, err := s.Pool.Query(r.Context(), `select l.entry_id, a.id, a.code, a.name, l.debit, l.credit from journal_lines l join ledger_accounts a on a.id = l.account_id
		where l.entry_id = any($1::uuid[]) order by l.entry_id, l.debit desc, l.id`, ids)
	if err != nil {
		return err
	}
	defer lrows.Close()
	for lrows.Next() {
		var entryID string
		var l JournalLine
		if err := lrows.Scan(&entryID, &l.AccountID, &l.AccountCode, &l.AccountName, &l.Debit, &l.Credit); err != nil {
			return err
		}
		i := index[entryID]
		entries[i].Lines = append(entries[i].Lines, l)
	}
	if err := lrows.Err(); err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[JournalEntry]{Items: entries, Total: total})
}

type ReportLine struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Amount int64  `json:"amount"`
}

type ProfitAndLoss struct {
	From          httpx.Date   `json:"from"`
	To            httpx.Date   `json:"to"`
	Income        []ReportLine `json:"income"`
	Expenses      []ReportLine `json:"expenses"`
	TotalIncome   int64        `json:"total_income"`
	TotalExpenses int64        `json:"total_expenses"`
	NetProfit     int64        `json:"net_profit"`
}

func monthStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func (s *Service) ProfitAndLoss(w http.ResponseWriter, r *http.Request) error {
	now := time.Now().UTC()
	from, err := httpx.QueryDate(r, "from", time.Date(now.Year(), 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		return err
	}
	to, err := httpx.QueryDate(r, "to", now)
	if err != nil {
		return err
	}
	rows, err := s.Pool.Query(r.Context(), `select a.code, a.name, a.type, sum(l.debit), sum(l.credit)
		from journal_lines l join journal_entries e on e.id = l.entry_id join ledger_accounts a on a.id = l.account_id
		where e.org_id = $1 and e.date between $2 and $3 and a.type in ('income','expense') group by a.id order by a.code`,
		org.FromContext(r.Context()).OrgID, from, to)
	if err != nil {
		return err
	}
	out := ProfitAndLoss{From: httpx.Date{Time: from}, To: httpx.Date{Time: to}, Income: []ReportLine{}, Expenses: []ReportLine{}}
	defer rows.Close()
	for rows.Next() {
		var l ReportLine
		var typ string
		var dr, cr int64
		if err := rows.Scan(&l.Code, &l.Name, &typ, &dr, &cr); err != nil {
			return err
		}
		l.Amount = normalBalance(typ, dr, cr)
		if l.Amount == 0 {
			continue
		}
		if typ == "income" {
			out.Income = append(out.Income, l)
			out.TotalIncome += l.Amount
		} else {
			out.Expenses = append(out.Expenses, l)
			out.TotalExpenses += l.Amount
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	out.NetProfit = out.TotalIncome - out.TotalExpenses
	return httpx.OK(w, out)
}

type BalanceSheet struct {
	AsOf             httpx.Date   `json:"as_of"`
	Assets           []ReportLine `json:"assets"`
	Liabilities      []ReportLine `json:"liabilities"`
	Equity           []ReportLine `json:"equity"`
	TotalAssets      int64        `json:"total_assets"`
	TotalLiabilities int64        `json:"total_liabilities"`
	TotalEquity      int64        `json:"total_equity"`
	Balanced         bool         `json:"balanced"`
}

func (s *Service) BalanceSheet(w http.ResponseWriter, r *http.Request) error {
	asOf, err := httpx.QueryDate(r, "as_of", time.Now().UTC())
	if err != nil {
		return err
	}
	accounts, err := s.accountBalances(r, asOf)
	if err != nil {
		return err
	}
	out := BalanceSheet{AsOf: httpx.Date{Time: asOf}, Assets: []ReportLine{}, Liabilities: []ReportLine{}, Equity: []ReportLine{}}
	var earnings int64
	for _, a := range accounts {
		l := ReportLine{Code: a.Code, Name: a.Name, Amount: a.Balance}
		switch a.Type {
		case "asset":
			if a.Balance != 0 || a.SystemKey != nil {
				out.Assets = append(out.Assets, l)
			}
			out.TotalAssets += a.Balance
		case "liability":
			if a.Balance != 0 || a.SystemKey != nil {
				out.Liabilities = append(out.Liabilities, l)
			}
			out.TotalLiabilities += a.Balance
		case "equity":
			if a.Balance != 0 || a.SystemKey != nil {
				out.Equity = append(out.Equity, l)
			}
			out.TotalEquity += a.Balance
		case "income":
			earnings += a.Balance
		case "expense":
			earnings -= a.Balance
		}
	}
	out.Equity = append(out.Equity, ReportLine{Code: "", Name: "Retained earnings", Amount: earnings})
	out.TotalEquity += earnings
	out.Balanced = out.TotalAssets == out.TotalLiabilities+out.TotalEquity
	return httpx.OK(w, out)
}

type AgingRow struct {
	CompanyID   string `json:"company_id"`
	CompanyName string `json:"company_name"`
	Current     int64  `json:"current"`
	Days1to30   int64  `json:"days_1_30"`
	Days31to60  int64  `json:"days_31_60"`
	Days61to90  int64  `json:"days_61_90"`
	Over90      int64  `json:"over_90"`
	Total       int64  `json:"total"`
}

func (s *Service) Aging(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.Pool.Query(r.Context(), `with open as (
		select d.company_id, co.name, d.total - d.amount_paid as bal, current_date - coalesce(d.due_date, d.issue_date) as late
		from documents d join companies co on co.id = d.company_id
		where d.org_id = $1 and d.kind = 'invoice' and d.status in ('sent','partial'))
		select company_id, name,
		coalesce(sum(bal) filter (where late <= 0), 0), coalesce(sum(bal) filter (where late between 1 and 30), 0),
		coalesce(sum(bal) filter (where late between 31 and 60), 0), coalesce(sum(bal) filter (where late between 61 and 90), 0),
		coalesce(sum(bal) filter (where late > 90), 0), sum(bal)
		from open group by company_id, name order by sum(bal) desc`, org.FromContext(r.Context()).OrgID)
	if err != nil {
		return err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (AgingRow, error) {
		var a AgingRow
		return a, row.Scan(&a.CompanyID, &a.CompanyName, &a.Current, &a.Days1to30, &a.Days31to60, &a.Days61to90, &a.Over90, &a.Total)
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, httpx.List[AgingRow]{Items: items, Total: len(items)})
}

type MonthPoint struct {
	Month    string `json:"month"`
	Income   int64  `json:"income"`
	Expenses int64  `json:"expenses"`
}

type Summary struct {
	InvoicedThisMonth  int64        `json:"invoiced_this_month"`
	CollectedThisMonth int64        `json:"collected_this_month"`
	ExpensesThisMonth  int64        `json:"expenses_this_month"`
	Receivables        int64        `json:"receivables"`
	Overdue            int64        `json:"overdue"`
	OverdueCount       int64        `json:"overdue_count"`
	CashAndBank        int64        `json:"cash_and_bank"`
	OpenQuotes         int64        `json:"open_quotes"`
	OpenQuotesValue    int64        `json:"open_quotes_value"`
	Months             []MonthPoint `json:"months"`
}

func (s *Service) Summary(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	orgID := org.FromContext(ctx).OrgID
	start := monthStart(time.Now().UTC())
	var out Summary
	err := s.Pool.QueryRow(ctx, `select
		coalesce((select sum(total) from documents where org_id = $1 and kind = 'invoice' and status not in ('draft','void') and issue_date >= $2), 0),
		coalesce((select sum(amount) from payments where org_id = $1 and date >= $2), 0),
		coalesce((select sum(amount) from expenses where org_id = $1 and date >= $2), 0),
		coalesce((select sum(total - amount_paid) from documents where org_id = $1 and kind = 'invoice' and status in ('sent','partial')), 0),
		coalesce((select sum(total - amount_paid) from documents where org_id = $1 and kind = 'invoice' and status in ('sent','partial') and due_date < current_date), 0),
		(select count(*) from documents where org_id = $1 and kind = 'invoice' and status in ('sent','partial') and due_date < current_date),
		coalesce((select sum(l.debit - l.credit) from journal_lines l join ledger_accounts a on a.id = l.account_id where a.org_id = $1 and a.system_key in ('cash','bank')), 0),
		(select count(*) from documents where org_id = $1 and kind = 'quote' and status in ('draft','sent','accepted')),
		coalesce((select sum(total) from documents where org_id = $1 and kind = 'quote' and status in ('draft','sent','accepted')), 0)`, orgID, start).
		Scan(&out.InvoicedThisMonth, &out.CollectedThisMonth, &out.ExpensesThisMonth, &out.Receivables, &out.Overdue, &out.OverdueCount,
			&out.CashAndBank, &out.OpenQuotes, &out.OpenQuotesValue)
	if err != nil {
		return err
	}
	rows, err := s.Pool.Query(ctx, `with months as (select generate_series(date_trunc('month', $2::date) - interval '5 months', date_trunc('month', $2::date), interval '1 month')::date as m)
		select to_char(m, 'YYYY-MM'),
		coalesce((select sum(l.credit - l.debit) from journal_lines l join journal_entries e on e.id = l.entry_id join ledger_accounts a on a.id = l.account_id
			where e.org_id = $1 and a.type = 'income' and date_trunc('month', e.date) = m), 0),
		coalesce((select sum(l.debit - l.credit) from journal_lines l join journal_entries e on e.id = l.entry_id join ledger_accounts a on a.id = l.account_id
			where e.org_id = $1 and a.type = 'expense' and date_trunc('month', e.date) = m), 0)
		from months order by m`, orgID, start)
	if err != nil {
		return err
	}
	out.Months, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (MonthPoint, error) {
		var p MonthPoint
		return p, row.Scan(&p.Month, &p.Income, &p.Expenses)
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, out)
}

package books

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Asmodeus8/oja/server/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	Pool *pgxpool.Pool
}

var defaultAccounts = []struct {
	Code, Name, Type, Key string
}{
	{"1000", "Cash on hand", "asset", "cash"},
	{"1010", "Bank", "asset", "bank"},
	{"1100", "Accounts receivable", "asset", "receivables"},
	{"2100", "VAT payable", "liability", "vat_payable"},
	{"3000", "Owner's equity", "equity", "equity"},
	{"4000", "Sales", "income", "sales"},
	{"4100", "Service income", "income", ""},
	{"5000", "Cost of goods sold", "expense", ""},
	{"6100", "Rent", "expense", ""},
	{"6200", "Salaries and wages", "expense", ""},
	{"6300", "Electricity and diesel", "expense", ""},
	{"6400", "Transport and logistics", "expense", ""},
	{"6500", "Software and subscriptions", "expense", ""},
	{"6600", "Marketing", "expense", ""},
	{"6900", "Other expenses", "expense", "other_expense"},
}

func Bootstrap(ctx context.Context, tx pgx.Tx, orgID string) error {
	for _, a := range defaultAccounts {
		var key any
		if a.Key != "" {
			key = a.Key
		}
		if _, err := tx.Exec(ctx, `insert into ledger_accounts(org_id, code, name, type, system_key) values($1,$2,$3,$4,$5)`,
			orgID, a.Code, a.Name, a.Type, key); err != nil {
			return err
		}
	}
	return nil
}

type Line struct {
	AccountID string
	Debit     int64
	Credit    int64
}

var errUnbalanced = errors.New("journal entry does not balance")

func checkBalanced(lines []Line) error {
	if len(lines) < 2 {
		return errors.New("journal entry needs at least two lines")
	}
	var dr, cr int64
	for _, l := range lines {
		if l.Debit < 0 || l.Credit < 0 || (l.Debit > 0) == (l.Credit > 0) {
			return fmt.Errorf("each line needs exactly one positive side")
		}
		dr += l.Debit
		cr += l.Credit
	}
	if dr != cr {
		return errUnbalanced
	}
	return nil
}

type Entry struct {
	OrgID    string
	UserID   string
	Date     time.Time
	Memo     string
	Source   string
	SourceID string
	Lines    []Line
}

func Post(ctx context.Context, tx pgx.Tx, e Entry) (string, error) {
	var lines []Line
	for _, l := range e.Lines {
		if l.Debit == 0 && l.Credit == 0 {
			continue
		}
		lines = append(lines, l)
	}
	if err := checkBalanced(lines); err != nil {
		return "", err
	}
	var user, source any
	if e.UserID != "" {
		user = e.UserID
	}
	if e.SourceID != "" {
		source = e.SourceID
	}
	var id string
	err := tx.QueryRow(ctx, `insert into journal_entries(org_id, date, memo, source, source_id, created_by) values($1,$2,$3,$4,$5,$6) returning id`,
		e.OrgID, e.Date, e.Memo, e.Source, source, user).Scan(&id)
	if err != nil {
		return "", err
	}
	for _, l := range lines {
		if _, err := tx.Exec(ctx, `insert into journal_lines(entry_id, account_id, debit, credit) values($1,$2,$3,$4)`, id, l.AccountID, l.Debit, l.Credit); err != nil {
			return "", err
		}
	}
	return id, nil
}

func Reverse(ctx context.Context, tx pgx.Tx, orgID, userID, sourceID, memo string, date time.Time) error {
	rows, err := tx.Query(ctx, `select l.account_id, sum(l.debit) - sum(l.credit) from journal_lines l join journal_entries e on e.id = l.entry_id
		where e.org_id = $1 and e.source_id::text = $2 group by l.account_id`, orgID, sourceID)
	if err != nil {
		return err
	}
	net, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Line, error) {
		var l Line
		var n int64
		err := row.Scan(&l.AccountID, &n)
		if n > 0 {
			l.Credit = n
		} else {
			l.Debit = -n
		}
		return l, err
	})
	if err != nil {
		return err
	}
	var lines []Line
	for _, l := range net {
		if l.Debit != 0 || l.Credit != 0 {
			lines = append(lines, l)
		}
	}
	if len(lines) == 0 {
		return nil
	}
	_, err = Post(ctx, tx, Entry{OrgID: orgID, UserID: userID, Date: date, Memo: memo, Source: "reversal", SourceID: sourceID, Lines: lines})
	return err
}

func systemAccount(ctx context.Context, q db.Q, orgID, key string) (string, error) {
	var id string
	err := q.QueryRow(ctx, `select id from ledger_accounts where org_id = $1 and system_key = $2`, orgID, key).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("organisation is missing its %s account", key)
	}
	return id, err
}

func accountOfType(ctx context.Context, q db.Q, orgID, id, typ string) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, `select exists(select 1 from ledger_accounts where org_id = $1 and id::text = $2 and type = $3
		and coalesce(system_key, '') not in ('receivables'))`, orgID, id, typ).Scan(&ok)
	return ok, err
}

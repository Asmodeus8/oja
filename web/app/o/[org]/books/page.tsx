"use client";

import { FileText, Plus, Receipt } from "lucide-react";
import { IncomeExpenseChart } from "@/components/charts";
import { DocStatus } from "@/components/books-ui";
import { useOrg } from "@/components/shell";
import { Card, CardHeader, LinkButton, PageHeader, Skeleton, Stat, Table } from "@/components/ui";
import { useQuery, type List } from "@/lib/api";
import { date, money } from "@/lib/format";
import type { BooksSummary, Doc } from "@/lib/types";

type Aging = { company_id: string; company_name: string; current: number; days_1_30: number; days_31_60: number; days_61_90: number; over_90: number; total: number };

export default function BooksOverview() {
  const { path, href, org } = useOrg();
  const s = useQuery<BooksSummary>(path("/books/summary"));
  const recent = useQuery<List<Doc>>(path("/books/invoices?limit=6"));
  const aging = useQuery<List<Aging>>(path("/books/reports/aging"));
  const c = org.currency;
  const buckets = aging.data?.items.reduce(
    (a, r) => ({ current: a.current + r.current, d30: a.d30 + r.days_1_30, d60: a.d60 + r.days_31_60, d90: a.d90 + r.days_61_90, over: a.over + r.over_90 }),
    { current: 0, d30: 0, d60: 0, d90: 0, over: 0 },
  );
  const bucketTotal = buckets ? Object.values(buckets).reduce((x, y) => x + y, 0) : 0;

  return (
    <>
      <PageHeader
        title="Books"
        sub="Every figure here is read from the double-entry ledger"
        actions={
          <>
            <LinkButton href={href("/books/expenses?new=1")} icon={<Receipt className="size-3.5" />}>
              Record expense
            </LinkButton>
            <LinkButton href={href("/books/quotes/new")} icon={<FileText className="size-3.5" />}>
              New quote
            </LinkButton>
            <LinkButton href={href("/books/invoices/new")} variant="primary" icon={<Plus className="size-4" />}>
              New invoice
            </LinkButton>
          </>
        }
      />
      <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <Stat label="Cash and bank" value={s.data ? money(s.data.cash_and_bank, c, { compact: true }) : "…"} />
        <Stat label="Invoiced this month" value={s.data ? money(s.data.invoiced_this_month, c, { compact: true }) : "…"} sub={s.data ? `${money(s.data.collected_this_month, c, { compact: true })} collected` : undefined} />
        <Stat
          label="Receivables"
          value={s.data ? money(s.data.receivables, c, { compact: true }) : "…"}
          sub={s.data?.overdue ? <span className="text-bad">{s.data.overdue_count} overdue · {money(s.data.overdue, c, { compact: true })}</span> : "Nothing overdue"}
          href={href("/books/invoices?status=overdue")}
        />
        <Stat label="Spent this month" value={s.data ? money(s.data.expenses_this_month, c, { compact: true }) : "…"} href={href("/books/expenses")} />
      </div>

      <div className="mt-4 grid gap-4 xl:grid-cols-[1fr_380px]">
        <Card pad={false}>
          <CardHeader title="Income and expenses" sub="Last six months" />
          <div className="p-4">{s.data ? <IncomeExpenseChart months={s.data.months} currency={c} /> : <Skeleton className="h-56" />}</div>
        </Card>
        <Card pad={false}>
          <CardHeader title="Who owes you" sub="Open invoices by days past due" />
          <div className="p-4">
            {buckets && bucketTotal > 0 ? (
              <>
                <div className="flex h-2.5 gap-0.5 overflow-hidden rounded-full">
                  {[
                    [buckets.current, "#14876b"],
                    [buckets.d30, "#d9a441"],
                    [buckets.d60, "#c97a2a"],
                    [buckets.d90, "#b4532a"],
                    [buckets.over, "#b3261e"],
                  ].map(([v, col], i) =>
                    (v as number) > 0 ? <div key={i} style={{ width: `${((v as number) / bucketTotal) * 100}%`, background: col as string }} /> : null,
                  )}
                </div>
                <dl className="num mt-4 grid grid-cols-5 gap-2 text-center text-[11.5px]">
                  {[
                    ["Current", buckets.current],
                    ["1–30", buckets.d30],
                    ["31–60", buckets.d60],
                    ["61–90", buckets.d90],
                    ["90+", buckets.over],
                  ].map(([k, v]) => (
                    <div key={k as string}>
                      <dt className="text-muted">{k}</dt>
                      <dd className="mt-0.5 font-medium text-ink">{money(v as number, c, { compact: true })}</dd>
                    </div>
                  ))}
                </dl>
                <ul className="mt-4 divide-y divide-line border-t border-line">
                  {aging.data?.items.slice(0, 5).map((r) => (
                    <li key={r.company_id} className="flex justify-between py-2 text-[13px]">
                      <span className="truncate">{r.company_name}</span>
                      <span className="num font-medium">{money(r.total, c)}</span>
                    </li>
                  ))}
                </ul>
              </>
            ) : aging.data ? (
              <p className="py-6 text-center text-[13px] text-muted">Every invoice is paid.</p>
            ) : (
              <Skeleton className="h-40" />
            )}
          </div>
        </Card>
      </div>

      <Card pad={false} className="mt-4">
        <CardHeader title="Recent invoices" action={<LinkButton href={href("/books/invoices")} size="sm" variant="ghost">All invoices</LinkButton>} />
        <Table
          loading={recent.loading}
          rows={recent.data?.items}
          rowKey={(d) => d.id}
          rowHref={(d) => href(`/books/invoices/${d.id}`)}
          columns={[
            { key: "n", header: "Number", cell: (d) => <span className="num">{d.number}</span> },
            { key: "c", header: "Customer", cell: (d) => d.company_name },
            { key: "d", header: "Date", hide: "md", cell: (d) => <span className="text-muted">{date(d.issue_date, true)}</span> },
            { key: "s", header: "Status", cell: (d) => <DocStatus doc={d} /> },
            { key: "t", header: "Total", align: "right", cell: (d) => <span className="num font-medium">{money(d.total, c)}</span> },
          ]}
        />
      </Card>
    </>
  );
}

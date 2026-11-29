"use client";

import { CheckCircle2, AlertTriangle, Printer } from "lucide-react";
import { useState } from "react";
import { useOrg } from "@/components/shell";
import { Button, Card, Field, Input, PageHeader, Skeleton, Tabs, cx } from "@/components/ui";
import { useQuery, type List } from "@/lib/api";
import { date, money, today } from "@/lib/format";
import type { ReportLine } from "@/lib/types";

type PnL = { from: string; to: string; income: ReportLine[]; expenses: ReportLine[]; total_income: number; total_expenses: number; net_profit: number };
type BS = { as_of: string; assets: ReportLine[]; liabilities: ReportLine[]; equity: ReportLine[]; total_assets: number; total_liabilities: number; total_equity: number; balanced: boolean };
type Aging = { company_id: string; company_name: string; current: number; days_1_30: number; days_31_60: number; days_61_90: number; over_90: number; total: number };

export default function Reports() {
  const [tab, setTab] = useState<"pnl" | "bs" | "aging">("pnl");
  const year = new Date().getFullYear();
  const [from, setFrom] = useState(`${year}-01-01`);
  const [to, setTo] = useState(today());
  const [asOf, setAsOf] = useState(today());
  return (
    <>
      <PageHeader
        title="Reports"
        actions={
          <Button icon={<Printer className="size-3.5" />} onClick={() => window.print()}>
            Print
          </Button>
        }
      />
      <div className="no-print mb-4 flex flex-wrap items-end gap-3">
        <Tabs
          value={tab}
          onChange={setTab}
          items={[
            { value: "pnl", label: "Profit and loss" },
            { value: "bs", label: "Balance sheet" },
            { value: "aging", label: "Receivables aging" },
          ]}
        />
        {tab === "pnl" && (
          <div className="flex items-end gap-2">
            <Field label="From">
              <Input type="date" value={from} onChange={(e) => setFrom(e.target.value)} className="w-40" />
            </Field>
            <Field label="To">
              <Input type="date" value={to} onChange={(e) => setTo(e.target.value)} className="w-40" />
            </Field>
          </div>
        )}
        {tab === "bs" && (
          <Field label="As of">
            <Input type="date" value={asOf} onChange={(e) => setAsOf(e.target.value)} className="w-40" />
          </Field>
        )}
      </div>
      {tab === "pnl" && <ProfitLoss from={from} to={to} />}
      {tab === "bs" && <BalanceSheet asOf={asOf} />}
      {tab === "aging" && <AgingReport />}
    </>
  );
}

function Section({ title, lines, total, totalLabel }: { title: string; lines: ReportLine[]; total: number; totalLabel: string }) {
  const { org } = useOrg();
  return (
    <div className="mb-6">
      <div className="mb-1 text-[11.5px] font-semibold tracking-wide text-muted uppercase">{title}</div>
      <table className="num w-full text-[13.5px]">
        <tbody className="divide-y divide-line">
          {lines.map((l) => (
            <tr key={l.code + l.name}>
              <td className="w-16 py-2 text-[12px] text-faint">{l.code}</td>
              <td className="py-2">{l.name}</td>
              <td className={cx("py-2 text-right", l.amount < 0 && "text-bad")}>{money(l.amount, org.currency)}</td>
            </tr>
          ))}
          {lines.length === 0 && (
            <tr>
              <td colSpan={3} className="py-2 text-muted">
                Nothing in this period
              </td>
            </tr>
          )}
          <tr className="border-t-2 border-ink/70 font-semibold">
            <td />
            <td className="py-2">{totalLabel}</td>
            <td className="py-2 text-right">{money(total, org.currency)}</td>
          </tr>
        </tbody>
      </table>
    </div>
  );
}

function ProfitLoss({ from, to }: { from: string; to: string }) {
  const { path, org } = useOrg();
  const r = useQuery<PnL>(path(`/books/reports/profit-and-loss?from=${from}&to=${to}`));
  if (!r.data) return <Skeleton className="h-96" />;
  const d = r.data;
  const margin = d.total_income ? d.net_profit / d.total_income : 0;
  return (
    <Card className="print-sheet max-w-3xl p-6 sm:p-8">
      <h2 className="text-[17px] font-semibold">{org.name}</h2>
      <p className="mb-6 text-[13px] text-muted">
        Profit and loss · {date(d.from)} to {date(d.to)}
      </p>
      <Section title="Income" lines={d.income} total={d.total_income} totalLabel="Total income" />
      <Section title="Expenses" lines={d.expenses} total={d.total_expenses} totalLabel="Total expenses" />
      <div className={cx("num flex items-center justify-between rounded-lg px-4 py-3 text-[15px] font-semibold", d.net_profit >= 0 ? "bg-good-soft text-good" : "bg-bad-soft text-bad")}>
        <span>{d.net_profit >= 0 ? "Net profit" : "Net loss"}</span>
        <span>
          {money(d.net_profit, org.currency)} <span className="ml-2 text-[12.5px] font-medium opacity-75">{Math.round(margin * 100)}% margin</span>
        </span>
      </div>
    </Card>
  );
}

function BalanceSheet({ asOf }: { asOf: string }) {
  const { path, org } = useOrg();
  const r = useQuery<BS>(path(`/books/reports/balance-sheet?as_of=${asOf}`));
  if (!r.data) return <Skeleton className="h-96" />;
  const d = r.data;
  return (
    <Card className="print-sheet max-w-3xl p-6 sm:p-8">
      <div className="mb-6 flex items-start justify-between gap-4">
        <div>
          <h2 className="text-[17px] font-semibold">{org.name}</h2>
          <p className="text-[13px] text-muted">Balance sheet as of {date(d.as_of)}</p>
        </div>
        {d.balanced ? (
          <span className="inline-flex items-center gap-1.5 text-[12.5px] font-medium text-good">
            <CheckCircle2 className="size-4" /> Balances
          </span>
        ) : (
          <span className="inline-flex items-center gap-1.5 text-[12.5px] font-medium text-bad">
            <AlertTriangle className="size-4" /> Out of balance
          </span>
        )}
      </div>
      <Section title="Assets" lines={d.assets} total={d.total_assets} totalLabel="Total assets" />
      <Section title="Liabilities" lines={d.liabilities} total={d.total_liabilities} totalLabel="Total liabilities" />
      <Section title="Equity" lines={d.equity} total={d.total_equity} totalLabel="Total equity" />
      <div className="num flex justify-between rounded-lg bg-sunken px-4 py-3 text-[14px] font-semibold">
        <span>Liabilities and equity</span>
        <span>{money(d.total_liabilities + d.total_equity, org.currency)}</span>
      </div>
    </Card>
  );
}

function AgingReport() {
  const { path, org } = useOrg();
  const r = useQuery<List<Aging>>(path("/books/reports/aging"));
  if (!r.data) return <Skeleton className="h-60" />;
  const cols: [keyof Aging, string][] = [
    ["current", "Current"],
    ["days_1_30", "1–30 days"],
    ["days_31_60", "31–60"],
    ["days_61_90", "61–90"],
    ["over_90", "90+"],
    ["total", "Total"],
  ];
  const totals = cols.map(([k]) => r.data!.items.reduce((s, x) => s + (x[k] as number), 0));
  return (
    <Card pad={false} className="print-sheet overflow-x-auto">
      <table className="num w-full text-[13.5px]">
        <thead>
          <tr className="border-b border-line text-[11.5px] tracking-wide text-muted uppercase">
            <th className="h-9 px-4 text-left font-medium">Customer</th>
            {cols.map(([k, l]) => (
              <th key={k} className="h-9 px-4 text-right font-medium">
                {l}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y divide-line">
          {r.data.items.map((x) => (
            <tr key={x.company_id}>
              <td className="h-11 px-4">{x.company_name}</td>
              {cols.map(([k]) => (
                <td key={k} className={cx("px-4 text-right", k === "total" && "font-semibold", (x[k] as number) === 0 && "text-faint", k !== "current" && k !== "total" && (x[k] as number) > 0 && "text-bad")}>
                  {(x[k] as number) === 0 ? "—" : money(x[k] as number, org.currency)}
                </td>
              ))}
            </tr>
          ))}
          <tr className="bg-[#fbfbf9] font-semibold">
            <td className="h-11 px-4">Total</td>
            {totals.map((t, i) => (
              <td key={i} className="px-4 text-right">
                {money(t, org.currency)}
              </td>
            ))}
          </tr>
        </tbody>
      </table>
    </Card>
  );
}

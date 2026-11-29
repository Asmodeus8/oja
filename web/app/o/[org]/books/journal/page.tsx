"use client";

import { useState } from "react";
import { useOrg } from "@/components/shell";
import { Badge, Card, PageHeader, Pager, SearchInput, Skeleton, Tabs, type Tone } from "@/components/ui";
import { useQuery, type List } from "@/lib/api";
import { date, label, money } from "@/lib/format";
import { useList } from "@/lib/use-list";
import type { Account } from "@/lib/types";

type Entry = { id: string; date: string; memo: string; source: string; lines: { account_code: string; account_name: string; debit: number; credit: number }[] };

const sourceTone: Record<string, Tone> = { invoice: "info", payment: "good", expense: "warn", reversal: "bad", opening: "plum" };

export default function Journal() {
  const { path, org } = useOrg();
  const [tab, setTab] = useState<"journal" | "accounts">("journal");
  const list = useList<Entry>(path("/books/journal"), {}, 25);
  const accounts = useQuery<List<Account>>(tab === "accounts" ? path("/books/accounts") : null);
  return (
    <>
      <PageHeader
        title="Ledger"
        sub="Every posting, debits on the left and credits on the right"
        actions={
          <>
            {tab === "journal" && <SearchInput value={list.q} onChange={list.setQ} placeholder="Search memos" className="w-56" />}
            <Tabs value={tab} onChange={setTab} items={[{ value: "journal", label: "Journal" }, { value: "accounts", label: "Chart of accounts" }]} />
          </>
        }
      />
      {tab === "journal" ? (
        <div className="space-y-2.5">
          {!list.data && <Skeleton className="h-60" />}
          {list.data?.items.map((e) => (
            <Card key={e.id} pad={false}>
              <div className="flex flex-wrap items-center gap-3 border-b border-line px-4 py-2.5">
                <span className="num w-24 text-[12.5px] text-muted">{date(e.date, true)}</span>
                <span className="text-[13.5px] font-medium">{e.memo}</span>
                <Badge tone={sourceTone[e.source] ?? "neutral"} className="ml-auto">
                  {label(e.source)}
                </Badge>
              </div>
              <table className="num w-full text-[13px]">
                <tbody>
                  {e.lines.map((l, i) => (
                    <tr key={i}>
                      <td className={l.credit ? "py-1.5 pl-12" : "py-1.5 pl-4"}>
                        <span className="mr-2 text-[11.5px] text-faint">{l.account_code}</span>
                        {l.account_name}
                      </td>
                      <td className="w-36 py-1.5 text-right">{l.debit ? money(l.debit, org.currency) : ""}</td>
                      <td className="w-36 py-1.5 pr-4 text-right">{l.credit ? money(l.credit, org.currency) : ""}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </Card>
          ))}
          {list.data && (
            <Card pad={false}>
              <Pager offset={list.offset} limit={list.limit} total={list.data.total} onChange={list.setOffset} />
            </Card>
          )}
        </div>
      ) : (
        <Card pad={false}>
          {!accounts.data ? (
            <Skeleton className="h-60" />
          ) : (
            <table className="num w-full text-[13.5px]">
              <thead>
                <tr className="border-b border-line text-[11.5px] tracking-wide text-muted uppercase">
                  <th className="h-9 w-20 px-4 text-left font-medium">Code</th>
                  <th className="h-9 px-4 text-left font-medium">Account</th>
                  <th className="h-9 px-4 text-left font-medium">Type</th>
                  <th className="h-9 px-4 text-right font-medium">Balance</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-line">
                {accounts.data.items.map((a) => (
                  <tr key={a.id}>
                    <td className="h-10 px-4 text-muted">{a.code}</td>
                    <td className="px-4">{a.name}</td>
                    <td className="px-4 text-muted">{label(a.type)}</td>
                    <td className="px-4 text-right">{a.balance ? money(a.balance, org.currency) : <span className="text-faint">—</span>}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </Card>
      )}
    </>
  );
}

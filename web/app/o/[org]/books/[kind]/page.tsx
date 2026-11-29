"use client";

import { FileText, Plus } from "lucide-react";
import { notFound, useSearchParams } from "next/navigation";
import { Suspense, use, useState } from "react";
import { DocStatus } from "@/components/books-ui";
import { useOrg } from "@/components/shell";
import { Card, Empty, LinkButton, PageHeader, Pager, SearchInput, Table, Tabs } from "@/components/ui";
import { date, money } from "@/lib/format";
import { useList } from "@/lib/use-list";
import type { Doc } from "@/lib/types";

const filters = {
  invoices: [
    { value: "", label: "All" },
    { value: "draft", label: "Draft" },
    { value: "sent", label: "Unpaid" },
    { value: "partial", label: "Part paid" },
    { value: "overdue", label: "Overdue" },
    { value: "paid", label: "Paid" },
  ],
  quotes: [
    { value: "", label: "All" },
    { value: "draft", label: "Draft" },
    { value: "sent", label: "Sent" },
    { value: "accepted", label: "Accepted" },
    { value: "converted", label: "Invoiced" },
    { value: "declined", label: "Declined" },
  ],
};

function DocList({ kind }: { kind: "invoices" | "quotes" }) {
  const { path, href, org } = useOrg();
  const sp = useSearchParams();
  const [status, setStatus] = useState(sp.get("status") ?? "");
  const list = useList<Doc>(path(`/books/${kind}`), { status });
  const isInv = kind === "invoices";
  const rows = list.data?.items;
  const total = rows?.reduce((s, d) => s + (isInv ? d.balance : d.total), 0) ?? 0;

  return (
    <>
      <PageHeader
        title={isInv ? "Invoices" : "Quotes"}
        sub={list.data ? `${list.data.total} ${isInv ? "invoices" : "quotes"}` : undefined}
        actions={
          <>
            <SearchInput value={list.q} onChange={list.setQ} placeholder="Number or customer" className="w-56" />
            <LinkButton href={href(`/books/${kind}/new`)} variant="primary" icon={<Plus className="size-4" />}>
              New {isInv ? "invoice" : "quote"}
            </LinkButton>
          </>
        }
      />
      <div className="mb-3">
        <Tabs value={status} onChange={setStatus} items={filters[kind]} />
      </div>
      <Card pad={false}>
        <Table
          loading={list.loading}
          rows={rows}
          rowKey={(d) => d.id}
          rowHref={(d) => href(`/books/${kind}/${d.id}`)}
          empty={
            <Empty
              icon={<FileText className="size-5" />}
              title={status || list.q ? "Nothing matches" : `No ${kind} yet`}
              action={!status && !list.q && <LinkButton href={href(`/books/${kind}/new`)}>Create one</LinkButton>}
            />
          }
          columns={[
            { key: "n", header: "Number", cell: (d) => <span className="num">{d.number}</span> },
            { key: "c", header: "Customer", cell: (d) => d.company_name },
            { key: "d", header: "Date", hide: "md", cell: (d) => <span className="text-muted">{date(d.issue_date, true)}</span> },
            {
              key: "due",
              header: isInv ? "Due" : "Valid until",
              hide: "lg",
              cell: (d) => <span className={d.overdue ? "font-medium text-bad" : "text-muted"}>{date(d.due_date, true)}</span>,
            },
            { key: "s", header: "Status", cell: (d) => <DocStatus doc={d} /> },
            { key: "t", header: "Total", align: "right", hide: "sm", cell: (d) => <span className="num">{money(d.total, org.currency)}</span> },
            ...(isInv
              ? [{ key: "b", header: "Balance", align: "right" as const, cell: (d: Doc) => <span className="num font-medium">{d.balance ? money(d.balance, org.currency) : <span className="text-faint">—</span>}</span> }]
              : []),
          ]}
        />
        {rows && rows.length > 0 && (
          <div className="flex justify-end gap-2 border-t border-line bg-[#fbfbf9] px-4 py-2.5 text-[13px]">
            <span className="text-muted">{isInv ? "Balance on this page" : "Value on this page"}</span>
            <span className="num font-semibold">{money(total, org.currency)}</span>
          </div>
        )}
        {list.data && <Pager offset={list.offset} limit={list.limit} total={list.data.total} onChange={list.setOffset} />}
      </Card>
    </>
  );
}

export default function DocListPage({ params }: { params: Promise<{ kind: string }> }) {
  const { kind } = use(params);
  if (kind !== "invoices" && kind !== "quotes") notFound();
  return (
    <Suspense>
      <DocList kind={kind} />
    </Suspense>
  );
}

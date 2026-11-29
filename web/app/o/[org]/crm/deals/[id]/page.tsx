"use client";

import { FileText, Pencil } from "lucide-react";
import { use, useState } from "react";
import { ActivityTimeline } from "@/components/activity-list";
import { DealDrawer } from "@/components/crm-forms";
import { DocStatus } from "@/components/books-ui";
import { useOrg } from "@/components/shell";
import { Badge, Button, Card, CardHeader, KV, LinkButton, PageHeader, Person, Skeleton, Table, cx } from "@/components/ui";
import { api, invalidate, useQuery, type List } from "@/lib/api";
import { date, money } from "@/lib/format";
import type { Deal, Doc, Stage } from "@/lib/types";
import Link from "next/link";

export default function DealPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const { path, href, org, toast } = useOrg();
  const deal = useQuery<Deal>(path(`/crm/deals/${id}`));
  const stages = useQuery<List<Stage>>(path("/crm/stages"));
  const quotes = useQuery<List<Doc>>(path(`/books/quotes?deal_id=${id}`));
  const invoices = useQuery<List<Doc>>(path(`/books/invoices?deal_id=${id}`));
  const [edit, setEdit] = useState(false);
  const d = deal.data;

  async function move(stageId: string) {
    await api(path(`/crm/deals/${id}`), { method: "PATCH", body: { stage_id: stageId } });
    invalidate(path("/crm"));
    toast("Stage updated");
  }

  if (!d) return <Skeleton className="h-40" />;
  const docs = [...(quotes.data?.items ?? []), ...(invoices.data?.items ?? [])];

  return (
    <>
      <PageHeader
        back={{ href: href("/crm"), label: "Pipeline" }}
        title={d.title}
        sub={
          d.company_name ? (
            <Link href={href(`/crm/companies/${d.company_id}`)} className="hover:text-brand">
              {d.company_name}
            </Link>
          ) : (
            "No company"
          )
        }
        actions={
          <>
            <LinkButton href={href(`/books/quotes/new?company_id=${d.company_id ?? ""}&deal_id=${d.id}`)} icon={<FileText className="size-3.5" />}>
              Create quote
            </LinkButton>
            <Button icon={<Pencil className="size-3.5" />} onClick={() => setEdit(true)}>
              Edit
            </Button>
          </>
        }
      />

      <div className="mb-5 flex overflow-x-auto rounded-lg border border-line bg-surface p-1">
        {stages.data?.items.map((s) => {
          const current = s.id === d.stage_id;
          const passed = !current && s.kind === "open" && d.stage_kind === "open" && s.position < (stages.data!.items.find((x) => x.id === d.stage_id)?.position ?? 0);
          return (
            <button
              key={s.id}
              onClick={() => !current && move(s.id)}
              className={cx(
                "flex-1 rounded-md px-3 py-1.5 text-[12.5px] font-medium whitespace-nowrap transition-colors",
                current
                  ? s.kind === "won"
                    ? "bg-good text-white"
                    : s.kind === "lost"
                      ? "bg-ink-2 text-white"
                      : "bg-brand text-white"
                  : passed
                    ? "text-brand hover:bg-brand-soft"
                    : "text-muted hover:bg-sunken hover:text-ink",
              )}
            >
              {s.name}
            </button>
          );
        })}
      </div>

      <div className="grid gap-4 lg:grid-cols-[340px_1fr]">
        <div className="space-y-4">
          <Card>
            <div className="text-[12px] text-muted">Deal value</div>
            <div className="num mt-0.5 text-[26px] font-semibold tracking-tight">{money(d.amount, org.currency)}</div>
            <div className="mt-1 text-[12.5px] text-muted">
              {d.stage_kind === "open" ? `${d.probability}% likely · ${money((d.amount * d.probability) / 100, org.currency)} weighted` : d.stage_kind === "won" ? `Won ${date(d.closed_at)}` : `Lost ${date(d.closed_at)}`}
            </div>
          </Card>
          <Card>
            <KV
              items={[
                ["Stage", <Badge key="s" tone={d.stage_kind === "won" ? "good" : d.stage_kind === "lost" ? "neutral" : "brand"}>{d.stage_name}</Badge>],
                ["Company", d.company_name],
                ["Contact", d.contact_name],
                ["Owner", <Person key="o" name={d.owner_name} />],
                ["Expected close", date(d.expected_close)],
                ["Created", date(d.created_at)],
              ]}
            />
          </Card>
          <Card pad={false}>
            <CardHeader title="Quotes and invoices" />
            {docs.length === 0 ? (
              <p className="px-4 py-5 text-[13px] text-muted">Nothing billed yet.</p>
            ) : (
              <Table
                rows={docs}
                rowKey={(x) => x.id}
                rowHref={(x) => href(`/books/${x.kind}s/${x.id}`)}
                columns={[
                  { key: "n", header: "Number", cell: (x) => x.number },
                  { key: "s", header: "Status", cell: (x) => <DocStatus doc={x} /> },
                  { key: "t", header: "Total", align: "right", cell: (x) => <span className="num">{money(x.total, org.currency, { compact: true })}</span> },
                ]}
              />
            )}
          </Card>
        </div>
        <ActivityTimeline filter={`deal_id=${d.id}`} defaults={{ deal_id: d.id, company_id: d.company_id ?? undefined, contact_id: d.contact_id ?? undefined }} />
      </div>
      <DealDrawer open={edit} onClose={() => setEdit(false)} deal={d} />
    </>
  );
}

"use client";

import { CalendarDays, Plus, Trophy } from "lucide-react";
import Link from "next/link";
import { useMemo, useState } from "react";
import { DealDrawer } from "@/components/crm-forms";
import { useOrg } from "@/components/shell";
import { Avatar, Badge, Button, Card, PageHeader, SearchInput, Skeleton, Table, Tabs, cx } from "@/components/ui";
import { api, invalidate, useQuery, type List } from "@/lib/api";
import { date, money } from "@/lib/format";
import type { Deal, Stage } from "@/lib/types";

export default function Pipeline() {
  const { path, href, org, toast } = useOrg();
  const stages = useQuery<List<Stage>>(path("/crm/stages"));
  const deals = useQuery<List<Deal>>(path("/crm/deals?limit=200"));
  const [view, setView] = useState<"board" | "list">("board");
  const [q, setQ] = useState("");
  const [drawer, setDrawer] = useState<{ open: boolean; stage?: string }>({ open: false });
  const [dragging, setDragging] = useState<string | null>(null);
  const [over, setOver] = useState<string | null>(null);
  const [local, setLocal] = useState<Record<string, { stage_id: string; position: number }>>({});

  const all = useMemo(
    () =>
      (deals.data?.items ?? [])
        .map((d) => (local[d.id] ? { ...d, ...local[d.id] } : d))
        .filter((d) => !q || `${d.title} ${d.company_name ?? ""}`.toLowerCase().includes(q.toLowerCase())),
    [deals.data, local, q],
  );
  const byStage = useMemo(() => {
    const m = new Map<string, Deal[]>();
    for (const d of all) m.set(d.stage_id, [...(m.get(d.stage_id) ?? []), d]);
    for (const [, v] of m) v.sort((a, b) => a.position - b.position);
    return m;
  }, [all]);

  const openTotal = all.filter((d) => stages.data?.items.find((s) => s.id === d.stage_id)?.kind === "open");

  async function drop(stageId: string, beforeId: string | null) {
    const id = dragging;
    setDragging(null);
    setOver(null);
    if (!id) return;
    const list = (byStage.get(stageId) ?? []).filter((d) => d.id !== id);
    const idx = beforeId ? list.findIndex((d) => d.id === beforeId) : list.length;
    const prev = list[idx - 1]?.position ?? (list[0] ? list[0].position - 1 : 1);
    const next = list[idx]?.position ?? prev + 2;
    const position = idx === 0 && list[0] ? list[0].position - 1 : (prev + next) / 2;
    const deal = all.find((d) => d.id === id);
    if (deal && deal.stage_id === stageId && Math.abs(deal.position - position) < 1e-9) return;
    setLocal((l) => ({ ...l, [id]: { stage_id: stageId, position } }));
    try {
      await api(path(`/crm/deals/${id}`), { method: "PATCH", body: { stage_id: stageId, position } });
      const st = stages.data?.items.find((s) => s.id === stageId);
      if (deal && deal.stage_id !== stageId) toast(st?.kind === "won" ? `Won: ${deal.title}` : `Moved to ${st?.name}`);
      invalidate(path("/crm"));
    } catch (e) {
      setLocal((l) => {
        const n = { ...l };
        delete n[id];
        return n;
      });
      toast((e as Error).message, "bad");
    }
  }

  return (
    <>
      <PageHeader
        title="Pipeline"
        sub={
          deals.data ? (
            <span className="num">
              {openTotal.length} open deals · {money(openTotal.reduce((s, d) => s + d.amount, 0), org.currency)}
            </span>
          ) : undefined
        }
        actions={
          <>
            <SearchInput value={q} onChange={setQ} placeholder="Search deals" className="w-56" />
            <Tabs
              value={view}
              onChange={setView}
              items={[
                { value: "board", label: "Board" },
                { value: "list", label: "List" },
              ]}
            />
            <Button variant="primary" icon={<Plus className="size-4" />} onClick={() => setDrawer({ open: true })}>
              New deal
            </Button>
          </>
        }
      />

      {view === "board" ? (
        <div className="-mx-4 overflow-x-auto px-4 pb-4 sm:-mx-6 sm:px-6 lg:-mx-8 lg:px-8">
          <div className="flex min-w-max gap-3">
            {!stages.data &&
              Array.from({ length: 5 }).map((_, i) => <Skeleton key={i} className="h-96 w-72" />)}
            {stages.data?.items.map((s) => {
              const items = byStage.get(s.id) ?? [];
              const total = items.reduce((sum, d) => sum + d.amount, 0);
              return (
                <div
                  key={s.id}
                  onDragOver={(e) => {
                    e.preventDefault();
                    setOver(s.id);
                  }}
                  onDragLeave={(e) => {
                    if (!e.currentTarget.contains(e.relatedTarget as Node)) setOver(null);
                  }}
                  onDrop={() => drop(s.id, null)}
                  className={cx(
                    "flex w-[272px] shrink-0 flex-col rounded-lg border transition-colors",
                    over === s.id ? "border-brand/40 bg-brand-soft/60" : "border-transparent bg-sunken/70",
                  )}
                >
                  <div className="flex items-center gap-2 px-3 pt-3 pb-2">
                    <span className={cx("size-2 rounded-full", s.kind === "won" ? "bg-good" : s.kind === "lost" ? "bg-faint" : "bg-brand")} />
                    <span className="text-[13px] font-semibold">{s.name}</span>
                    <span className="num text-[12px] text-muted">{items.length}</span>
                    {s.kind === "open" && <span className="ml-auto text-[11.5px] text-faint">{s.probability}%</span>}
                    {s.kind === "won" && <Trophy className="ml-auto size-3.5 text-good" />}
                  </div>
                  <div className="num px-3 pb-2 text-[12px] text-muted">{money(total, org.currency, { compact: true })}</div>
                  <div className="flex min-h-24 flex-1 flex-col gap-2 px-2 pb-2">
                    {items.map((d) => (
                      <Link
                        key={d.id}
                        href={href(`/crm/deals/${d.id}`)}
                        draggable
                        onDragStart={(e) => {
                          setDragging(d.id);
                          e.dataTransfer.effectAllowed = "move";
                        }}
                        onDragEnd={() => {
                          setDragging(null);
                          setOver(null);
                        }}
                        onDragOver={(e) => e.preventDefault()}
                        onDrop={(e) => {
                          e.stopPropagation();
                          drop(s.id, d.id);
                        }}
                        className={cx(
                          "group block rounded-md border border-line bg-surface p-3 shadow-[0_1px_1px_rgb(0_0_0/0.03)] transition hover:border-line-strong hover:shadow-[0_2px_6px_rgb(0_0_0/0.06)]",
                          dragging === d.id && "opacity-40",
                        )}
                      >
                        <div className="text-[13.5px] leading-snug font-medium text-ink group-hover:text-brand">{d.title}</div>
                        <div className="mt-0.5 truncate text-[12.5px] text-muted">{d.company_name ?? "No company"}</div>
                        <div className="mt-2.5 flex items-center gap-2">
                          <span className="num text-[13px] font-semibold">{money(d.amount, org.currency, { compact: true })}</span>
                          {d.expected_close && s.kind === "open" && (
                            <span
                              className={cx(
                                "inline-flex items-center gap-1 text-[11.5px]",
                                new Date(d.expected_close) < new Date() ? "text-bad" : "text-muted",
                              )}
                            >
                              <CalendarDays className="size-3" />
                              {date(d.expected_close, true)}
                            </span>
                          )}
                          <span className="ml-auto flex items-center gap-1.5">
                            {d.open_activities > 0 && <Badge tone="info">{d.open_activities}</Badge>}
                            <Avatar name={d.owner_name} size={20} />
                          </span>
                        </div>
                      </Link>
                    ))}
                    {s.kind === "open" && (
                      <button
                        onClick={() => setDrawer({ open: true, stage: s.id })}
                        className="flex h-8 items-center justify-center gap-1 rounded-md text-[12.5px] text-faint transition hover:bg-surface hover:text-ink"
                      >
                        <Plus className="size-3.5" /> Add deal
                      </button>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      ) : (
        <Card pad={false}>
          <Table
            loading={deals.loading}
            rows={all}
            rowKey={(d) => d.id}
            rowHref={(d) => href(`/crm/deals/${d.id}`)}
            columns={[
              { key: "title", header: "Deal", cell: (d) => d.title },
              { key: "company", header: "Company", cell: (d) => d.company_name ?? <span className="text-faint">—</span>, hide: "md" },
              {
                key: "stage",
                header: "Stage",
                cell: (d) => <Badge tone={d.stage_kind === "won" ? "good" : d.stage_kind === "lost" ? "neutral" : "brand"}>{d.stage_name}</Badge>,
              },
              { key: "close", header: "Close", cell: (d) => <span className="text-muted">{date(d.expected_close, true)}</span>, hide: "lg" },
              { key: "owner", header: "Owner", cell: (d) => <Avatar name={d.owner_name} size={22} />, hide: "md" },
              { key: "amount", header: "Value", align: "right", cell: (d) => <span className="num font-medium">{money(d.amount, org.currency)}</span> },
            ]}
          />
        </Card>
      )}
      <DealDrawer open={drawer.open} onClose={() => setDrawer({ open: false })} defaults={{ stage_id: drawer.stage }} />
    </>
  );
}

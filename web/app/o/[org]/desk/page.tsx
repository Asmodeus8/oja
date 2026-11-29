"use client";

import { Headset, Mail, MessageCircle, Phone, Plus, Globe, Store } from "lucide-react";
import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useState } from "react";
import { NewTicketDrawer, PriorityBadge, SlaChip, ticketTone } from "@/components/desk-ui";
import { useOrg } from "@/components/shell";
import { Avatar, Badge, Button, Card, Empty, PageHeader, Pager, SearchInput, Stat, Table, Tabs } from "@/components/ui";
import { useQuery } from "@/lib/api";
import { label, relative } from "@/lib/format";
import { useList } from "@/lib/use-list";
import type { Ticket } from "@/lib/types";

type Summary = { open: number; pending: number; unassigned: number; breached: number; resolved_this_week: number; avg_first_response_minutes: number; sla_met_rate: number };

const channelIcon: Record<string, typeof Mail> = { email: Mail, phone: Phone, whatsapp: MessageCircle, web: Globe, walk_in: Store };

function Desk() {
  const { path, href } = useOrg();
  const router = useRouter();
  const sp = useSearchParams();
  const [view, setView] = useState("active");
  const summary = useQuery<Summary>(path("/desk/summary"));
  const params: Record<string, string | undefined> =
    view === "mine" ? { mine: "true", view: "active" } : view === "resolved" ? { status: "resolved" } : view === "closed" ? { status: "closed" } : { view };
  const list = useList<Ticket>(path("/desk/tickets"), params);
  const [open, setOpen] = useState(() => !!sp.get("new"));
  const s = summary.data;
  const avg = s ? (s.avg_first_response_minutes < 60 ? `${Math.round(s.avg_first_response_minutes)}m` : `${(s.avg_first_response_minutes / 60).toFixed(1)}h`) : "…";

  return (
    <>
      <PageHeader
        title="Desk"
        actions={
          <>
            <SearchInput value={list.q} onChange={list.setQ} placeholder="Subject, number or company" className="w-60" />
            <Button variant="primary" icon={<Plus className="size-4" />} onClick={() => setOpen(true)}>
              New ticket
            </Button>
          </>
        }
      />
      <div className="mb-4 grid grid-cols-2 gap-3 lg:grid-cols-4">
        <Stat label="Open and pending" value={s ? s.open + s.pending : "…"} sub={s ? `${s.unassigned} unassigned` : undefined} />
        <Stat label="Past SLA" value={s?.breached ?? "…"} tone={s?.breached ? "bad" : undefined} sub="Needs attention now" />
        <Stat label="First reply" value={avg} sub="Average, last 30 days" />
        <Stat label="SLA met" value={s ? `${Math.round(s.sla_met_rate * 100)}%` : "…"} sub={s ? `${s.resolved_this_week} resolved this week` : undefined} tone={s && s.sla_met_rate >= 0.9 ? "good" : undefined} />
      </div>
      <div className="mb-3">
        <Tabs
          value={view}
          onChange={setView}
          items={[
            { value: "active", label: "Active" },
            { value: "mine", label: "Assigned to me" },
            { value: "unassigned", label: "Unassigned" },
            { value: "breached", label: "Past SLA" },
            { value: "resolved", label: "Resolved" },
            { value: "closed", label: "Closed" },
          ]}
        />
      </div>
      <Card pad={false}>
        <Table
          loading={list.loading}
          rows={list.data?.items}
          rowKey={(t) => t.id}
          rowHref={(t) => href(`/desk/${t.id}`)}
          empty={<Empty icon={<Headset className="size-5" />} title={view === "breached" ? "Nothing past its SLA" : "No tickets here"} />}
          columns={[
            {
              key: "s",
              header: "Ticket",
              cell: (t) => {
                const Icon = channelIcon[t.channel] ?? Mail;
                return (
                  <span className="flex min-w-0 items-start gap-2.5">
                    <Icon className="mt-0.5 size-3.5 shrink-0 text-muted" />
                    <span className="min-w-0">
                      <span className="block truncate">{t.subject}</span>
                      <span className="num block text-[12px] font-normal text-muted">
                        {t.number} · {t.company_name ?? t.contact_name ?? "Unknown customer"}
                      </span>
                    </span>
                  </span>
                );
              },
            },
            { key: "st", header: "Status", cell: (t) => <Badge tone={ticketTone[t.status]} dot>{label(t.status)}</Badge> },
            { key: "p", header: "Priority", hide: "sm", cell: (t) => <PriorityBadge p={t.priority} /> },
            { key: "sla", header: "SLA", hide: "md", cell: (t) => <SlaChip t={t} compact /> },
            { key: "a", header: "Assignee", hide: "lg", cell: (t) => (t.assignee_name ? <Avatar name={t.assignee_name} size={22} /> : <span className="text-[12px] text-faint">Nobody</span>) },
            { key: "u", header: "Updated", align: "right", hide: "sm", cell: (t) => <span className="text-[12.5px] text-muted">{relative(t.last_activity_at)}</span> },
          ]}
        />
        {list.data && <Pager offset={list.offset} limit={list.limit} total={list.data.total} onChange={list.setOffset} />}
      </Card>
      <NewTicketDrawer open={open} onClose={() => setOpen(false)} companyId={sp.get("company_id")} onCreated={(t) => router.push(href(`/desk/${t.id}`))} />
    </>
  );
}

export default function DeskPage() {
  return (
    <Suspense>
      <Desk />
    </Suspense>
  );
}

"use client";

import { AlertTriangle, ArrowUpRight, CalendarClock, CheckCircle2, Phone, Users as UsersIcon, Video, ListTodo, StickyNote } from "lucide-react";
import Link from "next/link";
import { IncomeExpenseChart, StageBar } from "@/components/charts";
import { useOrg } from "@/components/shell";
import { Badge, Card, CardHeader, Empty, Skeleton, Stat, cx } from "@/components/ui";
import { api, invalidate, useQuery, type List } from "@/lib/api";
import { date, money, relative } from "@/lib/format";
import type { Activity, BooksSummary, CrmSummary, Doc, Ticket } from "@/lib/types";

type ProjectsSummary = { active_projects: number; my_open_tasks: number; my_overdue_tasks: number; tasks_due_this_week: number };
type DeskSummary = { open: number; pending: number; unassigned: number; breached: number };
type PeopleSummary = { headcount: number; on_leave_today: number; pending_leave: number; checked_in_today: number };

const activityIcon = { call: Phone, meeting: Video, task: ListTodo, note: StickyNote };

function greeting() {
  const h = new Date().getHours();
  return h < 12 ? "Good morning" : h < 17 ? "Good afternoon" : "Good evening";
}

export default function Home() {
  const { org, me, path, href, toast } = useOrg();
  const books = useQuery<BooksSummary>(path("/books/summary"));
  const crm = useQuery<CrmSummary>(path("/crm/summary"));
  const proj = useQuery<ProjectsSummary>(path("/projects/summary"));
  const desk = useQuery<DeskSummary>(path("/desk/summary"));
  const people = useQuery<PeopleSummary>(path("/people/summary"));
  const acts = useQuery<List<Activity>>(path("/crm/activities?state=open&mine=true&limit=6"));
  const overdue = useQuery<List<Doc>>(path("/books/invoices?status=overdue&limit=5"));
  const breached = useQuery<List<Ticket>>(path("/desk/tickets?view=breached&limit=5"));
  const c = org.currency;

  async function complete(a: Activity) {
    await api(path(`/crm/activities/${a.id}`), { method: "PATCH", body: { done: true } });
    invalidate(path("/crm"));
    toast("Marked done");
  }

  return (
    <>
      <div className="mb-6">
        <p className="text-[13px] text-muted">{new Intl.DateTimeFormat("en-GB", { weekday: "long", day: "numeric", month: "long" }).format(new Date())}</p>
        <h1 className="mt-0.5 text-[24px] font-semibold tracking-tight">
          {greeting()}, {me.user.name.split(" ")[0]}
        </h1>
      </div>

      <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <Stat label="Cash and bank" value={books.data ? money(books.data.cash_and_bank, c, { compact: true }) : "…"} sub="Across all accounts" href={href("/books/reports")} />
        <Stat
          label="Owed to you"
          value={books.data ? money(books.data.receivables, c, { compact: true }) : "…"}
          sub={books.data?.overdue ? <span className="text-bad">{money(books.data.overdue, c, { compact: true })} overdue</span> : "Nothing overdue"}
          href={href("/books/invoices")}
        />
        <Stat
          label="Open pipeline"
          value={crm.data ? money(crm.data.open_value, c, { compact: true }) : "…"}
          sub={crm.data ? `${crm.data.open_deals} deals · ${money(crm.data.weighted_value, c, { compact: true })} weighted` : undefined}
          href={href("/crm")}
        />
        <Stat
          label="Won this month"
          value={crm.data ? money(crm.data.won_value_this_month, c, { compact: true }) : "…"}
          sub={crm.data ? `${crm.data.won_this_month} deals closed` : undefined}
          tone={crm.data?.won_value_this_month ? "good" : undefined}
          href={href("/crm?status=won")}
        />
      </div>

      <div className="mt-4 grid gap-4 xl:grid-cols-[1fr_380px]">
        <Card pad={false}>
          <CardHeader
            title="Income and expenses"
            sub="Last six months, from the ledger"
            action={
              <Link href={href("/books/reports")} className="inline-flex items-center gap-1 text-[12.5px] font-medium text-brand hover:underline">
                Reports <ArrowUpRight className="size-3.5" />
              </Link>
            }
          />
          <div className="p-4">{books.data ? <IncomeExpenseChart months={books.data.months} currency={c} /> : <Skeleton className="h-56" />}</div>
        </Card>

        <Card pad={false}>
          <CardHeader title="Pipeline by stage" action={<Link href={href("/crm")} className="text-[12.5px] font-medium text-brand hover:underline">Open board</Link>} />
          <div className="p-4">{crm.data ? <StageBar stages={crm.data.by_stage} currency={c} /> : <Skeleton className="h-40" />}</div>
          <div className="grid grid-cols-3 divide-x divide-line border-t border-line text-center">
            <MiniStat label="Projects" value={proj.data?.active_projects} href={href("/projects")} />
            <MiniStat label="Open tickets" value={desk.data ? desk.data.open + desk.data.pending : undefined} href={href("/desk")} />
            <MiniStat label="Team today" value={people.data ? `${people.data.checked_in_today}/${people.data.headcount}` : undefined} href={href("/people/attendance")} />
          </div>
        </Card>
      </div>

      <div className="mt-4 grid gap-4 lg:grid-cols-3">
        <Card pad={false}>
          <CardHeader
            title="Your follow-ups"
            sub={acts.data ? `${acts.data.total} open · ${acts.data.items.filter((a) => a.due_at && new Date(a.due_at) < new Date()).length} overdue` : undefined}
            action={<Link href={href("/crm/activities")} className="text-[12.5px] font-medium text-brand hover:underline">All</Link>}
          />
          {acts.data?.items.length === 0 ? (
            <Empty icon={<CheckCircle2 className="size-5" />} title="You're all caught up" />
          ) : (
            <ul className="divide-y divide-line">
              {acts.data?.items.map((a) => {
                const Icon = activityIcon[a.kind];
                const late = a.due_at && new Date(a.due_at) < new Date();
                return (
                  <li key={a.id} className="group flex items-start gap-3 px-4 py-2.5">
                    <button
                      onClick={() => complete(a)}
                      className="mt-0.5 grid size-4.5 shrink-0 place-items-center rounded-full border border-line-strong text-transparent transition-colors hover:border-good hover:text-good"
                      aria-label="Mark done"
                    >
                      <CheckCircle2 className="size-4.5" />
                    </button>
                    <div className="min-w-0 flex-1">
                      <div className="truncate text-[13.5px]">{a.subject}</div>
                      <div className="flex items-center gap-1.5 truncate text-[12px] text-muted">
                        <Icon className="size-3" />
                        {a.deal_title ?? a.company_name ?? "No link"}
                      </div>
                    </div>
                    <span className={cx("num shrink-0 text-[12px]", late ? "font-medium text-bad" : "text-muted")}>{relative(a.due_at)}</span>
                  </li>
                );
              }) ?? <ListSkeleton />}
            </ul>
          )}
        </Card>

        <Card pad={false}>
          <CardHeader
            title="Overdue invoices"
            sub={books.data ? `${books.data.overdue_count} invoices · ${money(books.data.overdue, c)}` : undefined}
            action={<Link href={href("/books/invoices?status=overdue")} className="text-[12.5px] font-medium text-brand hover:underline">All</Link>}
          />
          {overdue.data?.items.length === 0 ? (
            <Empty icon={<CheckCircle2 className="size-5" />} title="Nobody owes you late" />
          ) : (
            <ul className="divide-y divide-line">
              {overdue.data?.items.map((d) => (
                <li key={d.id}>
                  <Link href={href(`/books/invoices/${d.id}`)} className="flex items-center gap-3 px-4 py-2.5 hover:bg-[#fafaf7]">
                    <div className="min-w-0 flex-1">
                      <div className="truncate text-[13.5px]">{d.company_name}</div>
                      <div className="text-[12px] text-muted">
                        {d.number} · due {date(d.due_date, true)}
                      </div>
                    </div>
                    <span className="num text-[13.5px] font-medium">{money(d.balance, c)}</span>
                  </Link>
                </li>
              )) ?? <ListSkeleton />}
            </ul>
          )}
        </Card>

        <Card pad={false}>
          <CardHeader
            title="Tickets past SLA"
            sub={desk.data ? `${desk.data.unassigned} unassigned · ${desk.data.breached} breached` : undefined}
            action={<Link href={href("/desk")} className="text-[12.5px] font-medium text-brand hover:underline">Desk</Link>}
          />
          {breached.data?.items.length === 0 ? (
            <Empty icon={<CheckCircle2 className="size-5" />} title="Every ticket is on time" />
          ) : (
            <ul className="divide-y divide-line">
              {breached.data?.items.map((t) => (
                <li key={t.id}>
                  <Link href={href(`/desk/${t.id}`)} className="flex items-center gap-3 px-4 py-2.5 hover:bg-[#fafaf7]">
                    <AlertTriangle className="size-4 shrink-0 text-bad" />
                    <div className="min-w-0 flex-1">
                      <div className="truncate text-[13.5px]">{t.subject}</div>
                      <div className="text-[12px] text-muted">
                        {t.number} · {t.company_name ?? "No company"}
                      </div>
                    </div>
                    <Badge tone={t.priority === "urgent" ? "bad" : t.priority === "high" ? "warn" : "neutral"}>{t.priority}</Badge>
                  </Link>
                </li>
              )) ?? <ListSkeleton />}
            </ul>
          )}
        </Card>
      </div>

      {(proj.data?.my_open_tasks || people.data?.pending_leave) ? (
        <div className="mt-4 flex flex-wrap gap-2 text-[13px]">
          {proj.data && proj.data.my_open_tasks > 0 && (
            <Link href={href("/projects/my-tasks")} className="inline-flex items-center gap-2 rounded-full border border-line bg-surface px-3 py-1.5 hover:border-line-strong">
              <ListTodo className="size-3.5 text-brand" />
              {proj.data.my_open_tasks} open tasks assigned to you
              {proj.data.my_overdue_tasks > 0 && <Badge tone="bad">{proj.data.my_overdue_tasks} late</Badge>}
            </Link>
          )}
          {people.data && people.data.pending_leave > 0 && (
            <Link href={href("/people/leave")} className="inline-flex items-center gap-2 rounded-full border border-line bg-surface px-3 py-1.5 hover:border-line-strong">
              <CalendarClock className="size-3.5 text-warn" />
              {people.data.pending_leave} leave requests waiting
            </Link>
          )}
          {people.data && people.data.on_leave_today > 0 && (
            <span className="inline-flex items-center gap-2 rounded-full border border-line bg-surface px-3 py-1.5 text-muted">
              <UsersIcon className="size-3.5" />
              {people.data.on_leave_today} on leave today
            </span>
          )}
        </div>
      ) : null}
    </>
  );
}

function MiniStat({ label, value, href }: { label: string; value?: number | string; href: string }) {
  return (
    <Link href={href} className="px-2 py-3 hover:bg-[#fafaf7]">
      <div className="num text-[17px] font-semibold">{value ?? "…"}</div>
      <div className="text-[11.5px] text-muted">{label}</div>
    </Link>
  );
}

function ListSkeleton() {
  return (
    <>
      {Array.from({ length: 4 }).map((_, i) => (
        <li key={i} className="px-4 py-3">
          <Skeleton className="h-4 w-2/3" />
          <Skeleton className="mt-1.5 h-3 w-1/3" />
        </li>
      ))}
    </>
  );
}

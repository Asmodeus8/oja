"use client";

import { CalendarPlus, Check, X } from "lucide-react";
import { useState } from "react";
import { EmployeePicker } from "@/components/pickers";
import { useOrg } from "@/components/shell";
import { whenOpen, Button, Card, CardHeader, Drawer, Empty, ErrorNote, Field, Input, PageHeader, Person, Progress, Select, Table, Tabs, Textarea, Badge, type Tone } from "@/components/ui";
import { api, invalidate, useMutation, useQuery, type List } from "@/lib/api";
import { addDays, date, label, today } from "@/lib/format";
import type { Leave } from "@/lib/types";

type Balance = { employee_id: string; employee_name: string; allowance: number; used: number; pending: number; remaining: number };
const tone: Record<Leave["status"], Tone> = { pending: "warn", approved: "good", rejected: "bad", cancelled: "neutral" };

export default function LeavePage() {
  const { path, can, toast, me } = useOrg();
  const [view, setView] = useState<"pending" | "upcoming" | "all" | "mine">(can("admin") ? "pending" : "mine");
  const qs = view === "pending" ? "status=pending" : view === "upcoming" ? "status=approved&when=upcoming" : view === "mine" ? "mine=true" : "";
  const list = useQuery<List<Leave>>(path(`/people/leave?${qs}&limit=100`));
  const balances = useQuery<List<Balance>>(path("/people/leave/balances"));
  const myDay = useQuery<{ linked: boolean; employee_id?: string }>(path("/people/attendance/today"));
  const [open, setOpen] = useState(false);

  const decide = useMutation(async (l: Leave, action: string) => {
    await api(path(`/people/leave/${l.id}/${action}`), { method: "POST" });
    invalidate(path("/people"));
    toast(`Leave ${action === "approve" ? "approved" : action === "reject" ? "rejected" : "cancelled"}`);
  });
  const mine = balances.data?.items.find((b) => b.employee_id === myDay.data?.employee_id);

  return (
    <>
      <PageHeader
        title="Leave"
        actions={
          <Button variant="primary" icon={<CalendarPlus className="size-4" />} onClick={() => setOpen(true)}>
            Request leave
          </Button>
        }
      />
      <ErrorNote error={decide.error} />
      <div className="grid gap-4 xl:grid-cols-[1fr_340px]">
        <div>
          <div className="mb-3">
            <Tabs
              value={view}
              onChange={setView}
              items={[
                ...(can("admin") ? [{ value: "pending" as const, label: "Waiting for approval" }] : []),
                { value: "upcoming", label: "Upcoming" },
                { value: "mine", label: "My requests" },
                { value: "all", label: "All" },
              ]}
            />
          </div>
          <Card pad={false}>
            <Table
              loading={list.loading}
              rows={list.data?.items}
              rowKey={(l) => l.id}
              empty={<Empty title={view === "pending" ? "No requests waiting" : "Nothing here"} />}
              columns={[
                { key: "e", header: "Person", cell: (l) => <Person name={l.employee_name} sub={l.department} /> },
                { key: "t", header: "Type", cell: (l) => label(l.type) },
                {
                  key: "d",
                  header: "Dates",
                  cell: (l) => (
                    <span className="num">
                      {date(l.start_date, true)}
                      {l.end_date !== l.start_date && ` – ${date(l.end_date, true)}`}
                      <span className="ml-1.5 text-muted">· {l.days}d</span>
                    </span>
                  ),
                },
                { key: "r", header: "Reason", hide: "lg", cell: (l) => <span className="line-clamp-1 text-ink-2">{l.reason || "—"}</span> },
                {
                  key: "s",
                  header: "Status",
                  align: "right",
                  cell: (l) =>
                    l.status === "pending" && can("admin") && l.employee_name !== me.user.name ? (
                      <span className="inline-flex gap-1.5">
                        <Button size="sm" icon={<X className="size-3.5" />} onClick={() => decide.run(l, "reject")}>
                          Reject
                        </Button>
                        <Button size="sm" variant="primary" icon={<Check className="size-3.5" />} onClick={() => decide.run(l, "approve")}>
                          Approve
                        </Button>
                      </span>
                    ) : (
                      <span className="inline-flex items-center gap-2">
                        <Badge tone={tone[l.status]}>{label(l.status)}</Badge>
                        {view === "mine" && (l.status === "pending" || l.status === "approved") && new Date(l.start_date) > new Date() && (
                          <button onClick={() => decide.run(l, "cancel")} className="text-[12px] text-muted hover:text-bad">
                            Cancel
                          </button>
                        )}
                      </span>
                    ),
                },
              ]}
            />
          </Card>
        </div>
        <div className="space-y-4">
          {mine && (
            <Card>
              <div className="text-[12px] font-medium text-muted">Your annual leave</div>
              <div className="num mt-1 text-[24px] font-semibold">
                {mine.remaining} <span className="text-[14px] font-normal text-muted">of {mine.allowance} days left</span>
              </div>
              <div className="mt-2">
                <Progress value={(mine.used + mine.pending) / Math.max(1, mine.allowance)} tone={mine.remaining < 3 ? "warn" : "brand"} />
              </div>
              <div className="mt-2 text-[12px] text-muted">
                {mine.used} taken · {mine.pending} waiting for approval
              </div>
            </Card>
          )}
          <Card pad={false}>
            <CardHeader title="Annual leave balances" sub={`${new Date().getFullYear()}`} />
            <ul className="divide-y divide-line">
              {balances.data?.items.map((b) => (
                <li key={b.employee_id} className="px-4 py-2.5">
                  <div className="flex justify-between text-[13px]">
                    <span>{b.employee_name}</span>
                    <span className="num text-muted">
                      <span className="font-medium text-ink">{b.remaining}</span> / {b.allowance}
                    </span>
                  </div>
                  <div className="mt-1.5">
                    <Progress value={(b.used + b.pending) / Math.max(1, b.allowance)} tone={b.remaining < 3 ? "warn" : "brand"} />
                  </div>
                </li>
              ))}
            </ul>
          </Card>
        </div>
      </div>
      <LeaveDrawer open={open} onClose={() => setOpen(false)} />
    </>
  );
}

function LeaveDrawerBody({ open, onClose }: { open: boolean; onClose: () => void }) {
  const { path, toast, can } = useOrg();
  const [form, setForm] = useState({ employee_id: null as string | null, type: "annual", start_date: addDays(today(), 7), end_date: addDays(today(), 8), reason: "" });
  const save = useMutation(async () => {
    await api(path("/people/leave"), { body: { ...form, employee_id: form.employee_id ?? "" } });
    invalidate(path("/people"));
    toast("Leave requested");
    onClose();
  });
  const f = save.error?.fields ?? {};
  return (
    <Drawer
      open={open}
      onClose={onClose}
      title="Request leave"
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" onClick={() => save.run()} busy={save.busy}>
            Submit request
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        {save.error && !Object.keys(f).length && <ErrorNote error={save.error} />}
        {f.employee_id && <ErrorNote error={{ message: f.employee_id }} />}
        {can("admin") && (
          <Field label="For" hint="Leave empty to request for yourself">
            <EmployeePicker value={form.employee_id} onChange={(v) => setForm({ ...form, employee_id: v })} placeholder="Myself" />
          </Field>
        )}
        <Field label="Type" error={f.type}>
          <Select value={form.type} onChange={(e) => setForm({ ...form, type: e.target.value })}>
            <option value="annual">Annual leave</option>
            <option value="sick">Sick leave</option>
            <option value="unpaid">Unpaid leave</option>
            <option value="maternity">Maternity</option>
            <option value="paternity">Paternity</option>
            <option value="other">Other</option>
          </Select>
        </Field>
        <div className="grid grid-cols-2 gap-3">
          <Field label="From" error={f.start_date}>
            <Input type="date" value={form.start_date} onChange={(e) => setForm({ ...form, start_date: e.target.value })} />
          </Field>
          <Field label="To" error={f.end_date}>
            <Input type="date" value={form.end_date} onChange={(e) => setForm({ ...form, end_date: e.target.value })} invalid={!!f.end_date} />
          </Field>
        </div>
        <Field label="Reason">
          <Textarea value={form.reason} onChange={(e) => setForm({ ...form, reason: e.target.value })} className="min-h-16" />
        </Field>
        <p className="text-[12px] text-muted">Weekends aren&apos;t counted. Overlapping requests and anything over your annual allowance are refused.</p>
      </div>
    </Drawer>
  );
}

const LeaveDrawer = whenOpen(LeaveDrawerBody);

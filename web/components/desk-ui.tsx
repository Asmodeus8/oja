"use client";

import { AlertTriangle, CheckCircle2, Clock } from "lucide-react";
import { useState } from "react";
import { api, invalidate, useMutation, useNow } from "@/lib/api";
import type { Priority, Ticket } from "@/lib/types";
import { CompanyPicker, ContactPicker } from "./pickers";
import { MemberSelect, useOrg } from "./shell";
import { Badge, Button, Drawer, ErrorNote, Field, Input, Select, Textarea, cx, whenOpen, type Tone } from "./ui";

export const ticketTone: Record<Ticket["status"], Tone> = { open: "info", pending: "warn", resolved: "good", closed: "neutral" };
export const priorityTone: Record<Priority, Tone> = { low: "neutral", medium: "info", high: "warn", urgent: "bad" };

function span(ms: number) {
  const m = Math.round(Math.abs(ms) / 60000);
  if (m < 60) return `${m}m`;
  const h = Math.floor(m / 60);
  if (h < 48) return `${h}h ${m % 60 ? `${m % 60}m` : ""}`.trim();
  return `${Math.round(h / 24)}d`;
}

export function SlaChip({ t, compact }: { t: Ticket; compact?: boolean }) {
  const now = useNow();
  if (t.status === "resolved" || t.status === "closed") {
    return t.resolution_breached ? (
      <span className="inline-flex items-center gap-1 text-[12px] text-muted">
        <AlertTriangle className="size-3.5 text-warn" /> Resolved late
      </span>
    ) : (
      <span className="inline-flex items-center gap-1 text-[12px] text-good">
        <CheckCircle2 className="size-3.5" /> {compact ? "On time" : "Resolved within SLA"}
      </span>
    );
  }
  const awaitingFirst = !t.first_responded_at;
  const due = new Date(awaitingFirst ? t.first_response_due : t.resolution_due).getTime();
  const left = due - now;
  const what = awaitingFirst ? "reply" : "resolve";
  if (left < 0)
    return (
      <span className="inline-flex items-center gap-1 text-[12px] font-medium text-bad">
        <AlertTriangle className="size-3.5" /> {compact ? `${span(left)} over` : `${span(left)} past ${what} target`}
      </span>
    );
  return (
    <span className={cx("inline-flex items-center gap-1 text-[12px]", left < 2 * 3600_000 ? "font-medium text-warn" : "text-muted")}>
      <Clock className="size-3.5" /> {compact ? `${span(left)} to ${what}` : `${span(left)} left to ${what}`}
    </span>
  );
}

function NewTicketDrawerBody({ open, onClose, companyId, onCreated }: { open: boolean; onClose: () => void; companyId?: string | null; onCreated?: (t: Ticket) => void }) {
  const { path, toast } = useOrg();
  const blank = () => ({
    subject: "",
    description: "",
    priority: "medium" as Priority,
    channel: "email",
    company_id: companyId ?? null,
    contact_id: null as string | null,
    assignee_id: null as string | null,
  });
  const [form, setForm] = useState(blank);
  const save = useMutation(async () => {
    const t = await api<Ticket>(path("/desk/tickets"), { body: form });
    invalidate(path("/desk"));
    toast(`${t.number} opened`);
    onCreated?.(t);
    onClose();
  });
  const f = save.error?.fields ?? {};
  return (
    <Drawer
      open={open}
      onClose={onClose}
      title="New ticket"
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" onClick={() => save.run()} busy={save.busy}>
            Open ticket
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        {save.error && !Object.keys(f).length && <ErrorNote error={save.error} />}
        <Field label="Subject" error={f.subject}>
          <Input value={form.subject} onChange={(e) => setForm({ ...form, subject: e.target.value })} autoFocus invalid={!!f.subject} />
        </Field>
        <Field label="What did the customer say?" error={f.description}>
          <Textarea value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} invalid={!!f.description} className="min-h-28" />
        </Field>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Priority">
            <Select value={form.priority} onChange={(e) => setForm({ ...form, priority: e.target.value as Priority })}>
              <option value="low">Low</option>
              <option value="medium">Medium</option>
              <option value="high">High</option>
              <option value="urgent">Urgent</option>
            </Select>
          </Field>
          <Field label="Channel">
            <Select value={form.channel} onChange={(e) => setForm({ ...form, channel: e.target.value })}>
              <option value="email">Email</option>
              <option value="phone">Phone</option>
              <option value="whatsapp">WhatsApp</option>
              <option value="web">Web</option>
              <option value="walk_in">Walk-in</option>
            </Select>
          </Field>
        </div>
        <Field label="Company">
          <CompanyPicker value={form.company_id} onChange={(v) => setForm({ ...form, company_id: v, contact_id: null })} />
        </Field>
        <Field label="Contact">
          <ContactPicker value={form.contact_id} onChange={(v) => setForm({ ...form, contact_id: v })} companyId={form.company_id} />
        </Field>
        <Field label="Assign to">
          <MemberSelect value={form.assignee_id} onChange={(v) => setForm({ ...form, assignee_id: v })} />
        </Field>
      </div>
    </Drawer>
  );
}

export function PriorityBadge({ p }: { p: Priority }) {
  return <Badge tone={priorityTone[p]}>{p[0].toUpperCase() + p.slice(1)}</Badge>;
}

export const NewTicketDrawer = whenOpen(NewTicketDrawerBody);

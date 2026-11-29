"use client";

import { Plus, Trash2 } from "lucide-react";
import { useState } from "react";
import { useOrg } from "@/components/shell";
import { whenOpen, Avatar, Badge, Button, Card, CardHeader, Drawer, ErrorNote, Field, Input, PageHeader, Pager, Select, Table, Tabs, Textarea } from "@/components/ui";
import { api, invalidate, useMutation, useQuery, type List } from "@/lib/api";
import { dateTime, label } from "@/lib/format";
import { useList } from "@/lib/use-list";
import type { AuditEvent, Member, Role } from "@/lib/types";

type SLA = { priority: string; first_response_hours: number; resolution_hours: number };

export default function Settings() {
  const { can } = useOrg();
  const [tab, setTab] = useState<"org" | "team" | "sla" | "audit">("org");
  return (
    <>
      <PageHeader title="Settings" />
      <div className="mb-4">
        <Tabs
          value={tab}
          onChange={setTab}
          items={[
            { value: "org", label: "Organisation" },
            { value: "team", label: "Team" },
            { value: "sla", label: "Support targets" },
            ...(can("admin") ? [{ value: "audit" as const, label: "Audit log" }] : []),
          ]}
        />
      </div>
      {tab === "org" && <OrgSettings />}
      {tab === "team" && <Team />}
      {tab === "sla" && <SlaSettings />}
      {tab === "audit" && <AuditLog />}
    </>
  );
}

function OrgSettings() {
  const { org, path, can, toast } = useOrg();
  const [form, setForm] = useState({ name: org.name, currency: org.currency, vat: String(org.vat_rate_bp / 100), address: org.address, email: org.email, phone: org.phone });
  const save = useMutation(async () => {
    await api(path("/"), { method: "PATCH", body: { name: form.name, currency: form.currency, vat_rate_bp: Math.round(Number(form.vat) * 100), address: form.address, email: form.email, phone: form.phone } });
    invalidate(path("/"));
    invalidate("/me");
    toast("Settings saved");
  });
  const f = save.error?.fields ?? {};
  const ro = !can("admin");
  return (
    <Card className="max-w-2xl">
      <div className="grid gap-4 sm:grid-cols-2">
        {save.error && !Object.keys(f).length && <ErrorNote error={save.error} />}
        <Field label="Organisation name" error={f.name} className="sm:col-span-2">
          <Input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} disabled={ro} />
        </Field>
        <Field label="Currency" error={f.currency}>
          <Select value={form.currency} onChange={(e) => setForm({ ...form, currency: e.target.value })} disabled={ro}>
            {["NGN", "GHS", "KES", "ZAR", "USD", "GBP", "EUR"].map((c) => (
              <option key={c}>{c}</option>
            ))}
          </Select>
        </Field>
        <Field label="VAT rate (%)" error={f.vat_rate_bp} hint="Applied to new quotes and invoices">
          <Input type="number" step="0.01" value={form.vat} onChange={(e) => setForm({ ...form, vat: e.target.value })} disabled={ro} />
        </Field>
        <Field label="Billing email">
          <Input type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} disabled={ro} />
        </Field>
        <Field label="Phone">
          <Input value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} disabled={ro} />
        </Field>
        <Field label="Address" hint="Printed on quotes and invoices" className="sm:col-span-2">
          <Textarea value={form.address} onChange={(e) => setForm({ ...form, address: e.target.value })} disabled={ro} className="min-h-16" />
        </Field>
      </div>
      {!ro && (
        <div className="mt-5 flex justify-end">
          <Button variant="primary" onClick={() => save.run()} busy={save.busy}>
            Save changes
          </Button>
        </div>
      )}
    </Card>
  );
}

function Team() {
  const { path, can, me, toast } = useOrg();
  const q = useQuery<List<Member>>(path("/members"));
  const [open, setOpen] = useState(false);
  const change = useMutation(async (m: Member, role: Role) => {
    await api(path(`/members/${m.user_id}`), { method: "PATCH", body: { role } });
    invalidate(path("/members"));
    toast(`${m.name} is now ${role}`);
  });
  const remove = useMutation(async (m: Member) => {
    if (!confirm(`Remove ${m.name} from the organisation?`)) return;
    await api(path(`/members/${m.user_id}`), { method: "DELETE" });
    invalidate(path("/members"));
    toast(`${m.name} removed`);
  });
  const isOwner = can("owner");
  return (
    <Card pad={false} className="max-w-3xl">
      <CardHeader
        title="Team"
        sub="Owners manage everything. Admins manage settings, people and the chart of accounts. Members do the day-to-day work."
        action={
          can("admin") && (
            <Button size="sm" variant="primary" icon={<Plus className="size-3.5" />} onClick={() => setOpen(true)}>
              Add member
            </Button>
          )
        }
      />
      <ErrorNote error={change.error ?? remove.error} />
      <Table
        rows={q.data?.items}
        loading={q.loading}
        rowKey={(m) => m.user_id}
        columns={[
          {
            key: "n",
            header: "Person",
            cell: (m) => (
              <span className="flex items-center gap-2.5">
                <Avatar name={m.name} size={28} />
                <span>
                  <span className="block font-medium">
                    {m.name} {m.user_id === me.user.id && <span className="font-normal text-muted">(you)</span>}
                  </span>
                  <span className="block text-[12px] text-muted">{m.email}</span>
                </span>
              </span>
            ),
          },
          {
            key: "r",
            header: "Role",
            cell: (m) =>
              isOwner && m.user_id !== me.user.id ? (
                <Select value={m.role} onChange={(e) => change.run(m, e.target.value as Role)} className="w-32">
                  <option value="owner">Owner</option>
                  <option value="admin">Admin</option>
                  <option value="member">Member</option>
                </Select>
              ) : (
                <Badge tone={m.role === "owner" ? "brand" : m.role === "admin" ? "info" : "neutral"}>{label(m.role)}</Badge>
              ),
          },
          {
            key: "x",
            header: "",
            align: "right",
            cell: (m) =>
              can("admin") && m.user_id !== me.user.id && (isOwner || m.role === "member") ? (
                <button onClick={() => remove.run(m)} className="rounded p-1 text-faint hover:text-bad" aria-label={`Remove ${m.name}`}>
                  <Trash2 className="size-3.5" />
                </button>
              ) : null,
          },
        ]}
      />
      <AddMember open={open} onClose={() => setOpen(false)} />
    </Card>
  );
}

function AddMemberBody({ open, onClose }: { open: boolean; onClose: () => void }) {
  const { path, toast, can } = useOrg();
  const [form, setForm] = useState({ email: "", name: "", role: "member" as Role, password: "" });
  const save = useMutation(async () => {
    await api(path("/members"), { body: form });
    invalidate(path("/members"));
    toast(`${form.email} added`);
    onClose();
  });
  const f = save.error?.fields ?? {};
  return (
    <Drawer
      open={open}
      onClose={onClose}
      title="Add a team member"
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" onClick={() => save.run()} busy={save.busy}>
            Add member
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        {save.error && !Object.keys(f).length && <ErrorNote error={save.error} />}
        <Field label="Email" error={f.email}>
          <Input type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} autoFocus invalid={!!f.email} />
        </Field>
        <Field label="Role" error={f.role}>
          <Select value={form.role} onChange={(e) => setForm({ ...form, role: e.target.value as Role })}>
            <option value="member">Member</option>
            {can("owner") && <option value="admin">Admin</option>}
          </Select>
        </Field>
        <div className="rounded-lg bg-sunken p-3 text-[12.5px] text-ink-2">If they don&apos;t have an Oja account yet, set their name and a starting password to share with them.</div>
        <Field label="Name" error={f.name}>
          <Input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} invalid={!!f.name} />
        </Field>
        <Field label="Starting password" error={f.password}>
          <Input type="text" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} invalid={!!f.password} />
        </Field>
      </div>
    </Drawer>
  );
}

function SlaSettings() {
  const { path, can, toast } = useOrg();
  const q = useQuery<List<SLA>>(path("/desk/sla"));
  const [draft, setRows] = useState<SLA[] | null>(null);
  const rows = draft ?? q.data?.items ?? [];
  const save = useMutation(async () => {
    await api(path("/desk/sla"), { method: "PUT", body: rows });
    invalidate(path("/desk"));
    toast("Support targets saved");
  });
  const ro = !can("admin");
  return (
    <Card pad={false} className="max-w-2xl">
      <CardHeader title="Support targets" sub="How fast your team should first reply to, and resolve, tickets of each priority" />
      <ErrorNote error={save.error} />
      <table className="num w-full text-[13.5px]">
        <thead>
          <tr className="border-b border-line text-[11.5px] tracking-wide text-muted uppercase">
            <th className="h-9 px-4 text-left font-medium">Priority</th>
            <th className="h-9 px-4 text-left font-medium">First reply within</th>
            <th className="h-9 px-4 text-left font-medium">Resolve within</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-line">
          {rows.map((r, i) => (
            <tr key={r.priority}>
              <td className="px-4 py-2.5 font-medium">{label(r.priority)}</td>
              {(["first_response_hours", "resolution_hours"] as const).map((k) => (
                <td key={k} className="px-4 py-2.5">
                  <span className="flex items-center gap-2">
                    <Input
                      type="number"
                      min={1}
                      value={r[k]}
                      disabled={ro}
                      onChange={(e) => setRows(rows.map((x, j) => (j === i ? { ...x, [k]: Number(e.target.value) } : x)))}
                      className="w-20 text-right"
                    />
                    <span className="text-muted">hours</span>
                  </span>
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      {!ro && (
        <div className="flex justify-end border-t border-line px-4 py-3">
          <Button variant="primary" onClick={() => save.run()} busy={save.busy}>
            Save targets
          </Button>
        </div>
      )}
    </Card>
  );
}

function AuditLog() {
  const { path } = useOrg();
  const list = useList<AuditEvent>(path("/audit"));
  return (
    <Card pad={false}>
      <CardHeader title="Audit log" sub="Every change anyone makes, newest first" />
      <Table
        rows={list.data?.items}
        loading={list.loading}
        rowKey={(a) => String(a.id)}
        columns={[
          { key: "w", header: "When", cell: (a) => <span className="num text-[12.5px] whitespace-nowrap text-muted">{dateTime(a.created_at)}</span> },
          { key: "u", header: "Who", cell: (a) => <span className="flex items-center gap-2"><Avatar name={a.user_name ?? "System"} size={20} />{a.user_name ?? "System"}</span> },
          { key: "e", header: "Area", hide: "md", cell: (a) => <Badge>{label(a.entity)}</Badge> },
          { key: "s", header: "What happened", cell: (a) => a.summary },
        ]}
      />
      {list.data && <Pager offset={list.offset} limit={list.limit} total={list.data.total} onChange={list.setOffset} />}
    </Card>
  );
}

const AddMember = whenOpen(AddMemberBody);

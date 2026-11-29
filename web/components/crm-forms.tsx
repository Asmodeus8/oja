"use client";

import { Phone, Video, ListTodo, StickyNote, Trash2 } from "lucide-react";
import { useState } from "react";
import { api, invalidate, useMutation, useQuery, type List } from "@/lib/api";
import type { Activity, Company, Contact, Deal, Stage } from "@/lib/types";
import { MoneyInput } from "./money-input";
import { CompanyPicker, ContactPicker, DealPicker } from "./pickers";
import { MemberSelect, useOrg } from "./shell";
import { Button, Drawer, ErrorNote, Field, Input, Select, Textarea, cx, whenOpen } from "./ui";

export const activityIcons = { call: Phone, meeting: Video, task: ListTodo, note: StickyNote };

function useEntityForm<T extends object>(initial: () => T) {
  const [form, setForm] = useState<T>(initial);
  const set = <K extends keyof T>(k: K, v: T[K]) => setForm((f) => ({ ...f, [k]: v }));
  return { form, set };
}

function DealDrawerBody({
  open,
  onClose,
  deal,
  defaults,
}: {
  open: boolean;
  onClose: () => void;
  deal?: Deal | null;
  defaults?: Partial<{ stage_id: string; company_id: string }>;
}) {
  const { path, org, toast, me } = useOrg();
  const stages = useQuery<List<Stage>>(path("/crm/stages"));
  const { form, set } = useEntityForm(() => ({
    title: deal?.title ?? "",
    amount: deal?.amount ?? 0,
    stage_id: deal?.stage_id ?? defaults?.stage_id ?? "",
    company_id: deal?.company_id ?? defaults?.company_id ?? null,
    contact_id: deal?.contact_id ?? null,
    owner_id: deal?.owner_id ?? me.user.id,
    expected_close: deal?.expected_close ?? "",
  }));
  const stageId = form.stage_id || stages.data?.items[0]?.id || "";
  const save = useMutation(async () => {
    const body = { ...form, stage_id: stageId, expected_close: form.expected_close || null };
    if (deal) await api(path(`/crm/deals/${deal.id}`), { method: "PATCH", body });
    else await api(path("/crm/deals"), { body });
    invalidate(path("/crm"));
    toast(deal ? "Deal updated" : "Deal created");
    onClose();
  });
  const remove = useMutation(async () => {
    if (!deal || !confirm(`Delete "${deal.title}"?`)) return;
    await api(path(`/crm/deals/${deal.id}`), { method: "DELETE" });
    invalidate(path("/crm"));
    toast("Deal deleted");
    onClose();
  });
  const f = save.error?.fields ?? {};
  return (
    <Drawer
      open={open}
      onClose={onClose}
      title={deal ? "Edit deal" : "New deal"}
      footer={
        <>
          {deal && (
            <Button variant="ghost" className="mr-auto text-bad" icon={<Trash2 className="size-3.5" />} onClick={() => remove.run()} busy={remove.busy}>
              Delete
            </Button>
          )}
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" onClick={() => save.run()} busy={save.busy}>
            {deal ? "Save" : "Create deal"}
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={(e) => {
          e.preventDefault();
          save.run();
        }}
      >
        {save.error && !Object.keys(f).length && <ErrorNote error={save.error} />}
        <Field label="Title" error={f.title}>
          <Input value={form.title} onChange={(e) => set("title", e.target.value)} autoFocus invalid={!!f.title} placeholder="e.g. Clinic backup power, 20kVA" />
        </Field>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Value" error={f.amount}>
            <MoneyInput value={form.amount} onChange={(v) => set("amount", v)} currency={org.currency} />
          </Field>
          <Field label="Stage" error={f.stage_id}>
            <Select value={stageId} onChange={(e) => set("stage_id", e.target.value)}>
              {stages.data?.items.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}
                </option>
              ))}
            </Select>
          </Field>
        </div>
        <Field label="Company" error={f.company_id}>
          <CompanyPicker value={form.company_id} onChange={(v) => setFormCompany(v)} />
        </Field>
        <Field label="Contact" error={f.contact_id}>
          <ContactPicker value={form.contact_id} onChange={(v) => set("contact_id", v)} companyId={form.company_id} />
        </Field>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Owner">
            <MemberSelect value={form.owner_id} onChange={(v) => set("owner_id", v ?? "")} />
          </Field>
          <Field label="Expected close" error={f.expected_close}>
            <Input type="date" value={form.expected_close ?? ""} onChange={(e) => set("expected_close", e.target.value)} />
          </Field>
        </div>
        <button type="submit" className="hidden" />
      </form>
    </Drawer>
  );

  function setFormCompany(v: string | null) {
    set("company_id", v);
    set("contact_id", null);
  }
}

function CompanyDrawerBody({ open, onClose, company, onSaved }: { open: boolean; onClose: () => void; company?: Company | null; onSaved?: (c: Company) => void }) {
  const { path, toast, me } = useOrg();
  const { form, set } = useEntityForm(() => ({
    name: company?.name ?? "",
    industry: company?.industry ?? "",
    email: company?.email ?? "",
    phone: company?.phone ?? "",
    website: company?.website ?? "",
    address: company?.address ?? "",
    owner_id: company?.owner_id ?? me.user.id,
  }));
  const save = useMutation(async () => {
    const c = company
      ? await api<Company>(path(`/crm/companies/${company.id}`), { method: "PATCH", body: form })
      : await api<Company>(path("/crm/companies"), { body: form });
    invalidate(path("/crm"));
    toast(company ? "Company updated" : "Company added");
    onSaved?.(c);
    onClose();
  });
  const f = save.error?.fields ?? {};
  return (
    <Drawer
      open={open}
      onClose={onClose}
      title={company ? "Edit company" : "New company"}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" onClick={() => save.run()} busy={save.busy}>
            {company ? "Save" : "Add company"}
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={(e) => {
          e.preventDefault();
          save.run();
        }}
      >
        {save.error && !Object.keys(f).length && <ErrorNote error={save.error} />}
        <Field label="Name" error={f.name}>
          <Input value={form.name} onChange={(e) => set("name", e.target.value)} autoFocus invalid={!!f.name} />
        </Field>
        <Field label="Industry">
          <Input value={form.industry} onChange={(e) => set("industry", e.target.value)} placeholder="e.g. Healthcare" />
        </Field>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Email">
            <Input type="email" value={form.email} onChange={(e) => set("email", e.target.value)} />
          </Field>
          <Field label="Phone">
            <Input value={form.phone} onChange={(e) => set("phone", e.target.value)} />
          </Field>
        </div>
        <Field label="Website">
          <Input value={form.website} onChange={(e) => set("website", e.target.value)} placeholder="https://" />
        </Field>
        <Field label="Address">
          <Textarea value={form.address} onChange={(e) => set("address", e.target.value)} className="min-h-16" />
        </Field>
        <Field label="Account owner">
          <MemberSelect value={form.owner_id} onChange={(v) => set("owner_id", v ?? "")} />
        </Field>
        <button type="submit" className="hidden" />
      </form>
    </Drawer>
  );
}

function ContactDrawerBody({ open, onClose, contact, companyId }: { open: boolean; onClose: () => void; contact?: Contact | null; companyId?: string }) {
  const { path, toast, me } = useOrg();
  const { form, set } = useEntityForm(() => ({
    first_name: contact?.first_name ?? "",
    last_name: contact?.last_name ?? "",
    title: contact?.title ?? "",
    email: contact?.email ?? "",
    phone: contact?.phone ?? "",
    company_id: contact?.company_id ?? companyId ?? null,
    owner_id: contact?.owner_id ?? me.user.id,
  }));
  const save = useMutation(async () => {
    if (contact) await api(path(`/crm/contacts/${contact.id}`), { method: "PATCH", body: form });
    else await api(path("/crm/contacts"), { body: form });
    invalidate(path("/crm"));
    toast(contact ? "Contact updated" : "Contact added");
    onClose();
  });
  const remove = useMutation(async () => {
    if (!contact || !confirm(`Delete ${contact.first_name}?`)) return;
    await api(path(`/crm/contacts/${contact.id}`), { method: "DELETE" });
    invalidate(path("/crm"));
    toast("Contact deleted");
    onClose();
  });
  const f = save.error?.fields ?? {};
  return (
    <Drawer
      open={open}
      onClose={onClose}
      title={contact ? `${contact.first_name} ${contact.last_name}` : "New contact"}
      footer={
        <>
          {contact && (
            <Button variant="ghost" className="mr-auto text-bad" icon={<Trash2 className="size-3.5" />} onClick={() => remove.run()} busy={remove.busy}>
              Delete
            </Button>
          )}
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" onClick={() => save.run()} busy={save.busy}>
            {contact ? "Save" : "Add contact"}
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={(e) => {
          e.preventDefault();
          save.run();
        }}
      >
        {save.error && !Object.keys(f).length && <ErrorNote error={save.error} />}
        <div className="grid grid-cols-2 gap-3">
          <Field label="First name" error={f.first_name}>
            <Input value={form.first_name} onChange={(e) => set("first_name", e.target.value)} autoFocus invalid={!!f.first_name} />
          </Field>
          <Field label="Last name">
            <Input value={form.last_name} onChange={(e) => set("last_name", e.target.value)} />
          </Field>
        </div>
        <Field label="Job title">
          <Input value={form.title} onChange={(e) => set("title", e.target.value)} />
        </Field>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Email" error={f.email}>
            <Input type="email" value={form.email} onChange={(e) => set("email", e.target.value)} invalid={!!f.email} />
          </Field>
          <Field label="Phone">
            <Input value={form.phone} onChange={(e) => set("phone", e.target.value)} />
          </Field>
        </div>
        <Field label="Company">
          <CompanyPicker value={form.company_id} onChange={(v) => set("company_id", v)} />
        </Field>
        <Field label="Owner">
          <MemberSelect value={form.owner_id} onChange={(v) => set("owner_id", v ?? "")} />
        </Field>
        <button type="submit" className="hidden" />
      </form>
    </Drawer>
  );
}

function localInput(iso?: string | null) {
  const d = iso ? new Date(iso) : new Date(Date.now() + 86_400_000);
  if (!iso) d.setHours(10, 0, 0, 0);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function ActivityDrawerBody({
  open,
  onClose,
  activity,
  defaults,
}: {
  open: boolean;
  onClose: () => void;
  activity?: Activity | null;
  defaults?: Partial<{ deal_id: string; company_id: string; contact_id: string; kind: Activity["kind"] }>;
}) {
  const { path, toast, me } = useOrg();
  const { form, set } = useEntityForm(() => ({
    kind: activity?.kind ?? defaults?.kind ?? ("call" as Activity["kind"]),
    subject: activity?.subject ?? "",
    body: activity?.body ?? "",
    due_at: localInput(activity?.due_at),
    deal_id: activity?.deal_id ?? defaults?.deal_id ?? null,
    company_id: activity?.company_id ?? defaults?.company_id ?? null,
    contact_id: activity?.contact_id ?? defaults?.contact_id ?? null,
    owner_id: activity?.owner_id ?? me.user.id,
  }));
  const save = useMutation(async () => {
    const body: Record<string, unknown> = { kind: form.kind, subject: form.subject, body: form.body, owner_id: form.owner_id };
    if (form.kind !== "note") body.due_at = new Date(form.due_at).toISOString();
    if (activity) await api(path(`/crm/activities/${activity.id}`), { method: "PATCH", body });
    else await api(path("/crm/activities"), { body: { ...body, deal_id: form.deal_id, company_id: form.company_id, contact_id: form.contact_id } });
    invalidate(path("/crm"));
    toast(activity ? "Activity updated" : form.kind === "note" ? "Note added" : "Activity scheduled");
    onClose();
  });
  const remove = useMutation(async () => {
    if (!activity) return;
    await api(path(`/crm/activities/${activity.id}`), { method: "DELETE" });
    invalidate(path("/crm"));
    toast("Activity deleted");
    onClose();
  });
  const f = save.error?.fields ?? {};
  return (
    <Drawer
      open={open}
      onClose={onClose}
      title={activity ? "Edit activity" : "Log activity"}
      footer={
        <>
          {activity && (
            <Button variant="ghost" className="mr-auto text-bad" icon={<Trash2 className="size-3.5" />} onClick={() => remove.run()} busy={remove.busy}>
              Delete
            </Button>
          )}
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" onClick={() => save.run()} busy={save.busy}>
            Save
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={(e) => {
          e.preventDefault();
          save.run();
        }}
      >
        {save.error && !Object.keys(f).length && <ErrorNote error={save.error} />}
        <div className="grid grid-cols-4 gap-1.5">
          {(Object.keys(activityIcons) as Activity["kind"][]).map((k) => {
            const Icon = activityIcons[k];
            return (
              <button
                type="button"
                key={k}
                onClick={() => set("kind", k)}
                className={cx(
                  "flex flex-col items-center gap-1 rounded-md border py-2 text-[12px] font-medium capitalize transition-colors",
                  form.kind === k ? "border-brand bg-brand-soft text-brand-ink" : "border-line-strong text-ink-2 hover:bg-sunken",
                )}
              >
                <Icon className="size-4" />
                {k}
              </button>
            );
          })}
        </div>
        <Field label="Subject" error={f.subject}>
          <Input value={form.subject} onChange={(e) => set("subject", e.target.value)} autoFocus invalid={!!f.subject} />
        </Field>
        {form.kind !== "note" && (
          <Field label="Due">
            <Input type="datetime-local" value={form.due_at} onChange={(e) => set("due_at", e.target.value)} />
          </Field>
        )}
        <Field label="Details">
          <Textarea value={form.body} onChange={(e) => set("body", e.target.value)} />
        </Field>
        {!activity && (
          <>
            <Field label="Deal">
              <DealPicker value={form.deal_id} onChange={(v) => set("deal_id", v)} />
            </Field>
            <Field label="Company">
              <CompanyPicker value={form.company_id} onChange={(v) => set("company_id", v)} />
            </Field>
          </>
        )}
        <Field label="Owner">
          <MemberSelect value={form.owner_id} onChange={(v) => set("owner_id", v ?? "")} />
        </Field>
        <button type="submit" className="hidden" />
      </form>
    </Drawer>
  );
}

export const DealDrawer = whenOpen(DealDrawerBody);

export const CompanyDrawer = whenOpen(CompanyDrawerBody);

export const ContactDrawer = whenOpen(ContactDrawerBody);

export const ActivityDrawer = whenOpen(ActivityDrawerBody);

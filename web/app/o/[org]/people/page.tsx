"use client";

import { Plus, Users } from "lucide-react";
import { useState } from "react";
import { MoneyInput } from "@/components/money-input";
import { EmployeePicker } from "@/components/pickers";
import { MemberSelect, useOrg } from "@/components/shell";
import { whenOpen, Avatar, Badge, Button, Card, Drawer, Empty, ErrorNote, Field, Input, PageHeader, SearchInput, Select, Stat, Table, Tabs } from "@/components/ui";
import { api, invalidate, useMutation, useQuery, type List } from "@/lib/api";
import { date, label, money, today } from "@/lib/format";
import { useList } from "@/lib/use-list";
import type { Employee } from "@/lib/types";

type Summary = { headcount: number; on_leave_today: number; pending_leave: number; checked_in_today: number; joined_this_year: number; monthly_payroll: number | null; departments: number };

export default function Directory() {
  const { path, org, can } = useOrg();
  const [dept, setDept] = useState("");
  const summary = useQuery<Summary>(path("/people/summary"));
  const depts = useQuery<List<{ name: string; count: number }>>(path("/people/departments"));
  const list = useList<Employee>(path("/people/employees"), { department: dept }, 200);
  const [edit, setEdit] = useState<{ open: boolean; e?: Employee | null }>({ open: false });
  const s = summary.data;

  return (
    <>
      <PageHeader
        title="People"
        actions={
          <>
            <SearchInput value={list.q} onChange={list.setQ} placeholder="Name, role or email" className="w-56" />
            {can("admin") && (
              <Button variant="primary" icon={<Plus className="size-4" />} onClick={() => setEdit({ open: true, e: null })}>
                Add person
              </Button>
            )}
          </>
        }
      />
      <div className="mb-4 grid grid-cols-2 gap-3 lg:grid-cols-4">
        <Stat label="Headcount" value={s?.headcount ?? "…"} sub={s ? `${s.departments} departments · ${s.joined_this_year} joined this year` : undefined} />
        <Stat label="In today" value={s ? `${s.checked_in_today}` : "…"} sub={s ? `of ${s.headcount} checked in` : undefined} />
        <Stat label="On leave today" value={s?.on_leave_today ?? "…"} sub={s?.pending_leave ? `${s.pending_leave} requests waiting` : "No requests waiting"} />
        {s?.monthly_payroll != null ? <Stat label="Monthly payroll" value={money(s.monthly_payroll, org.currency, { compact: true })} sub="Gross, active staff" /> : <Stat label="Departments" value={s?.departments ?? "…"} />}
      </div>
      <div className="mb-3">
        <Tabs value={dept} onChange={setDept} items={[{ value: "", label: "Everyone", count: s?.headcount }, ...(depts.data?.items.map((d) => ({ value: d.name, label: d.name, count: d.count })) ?? [])]} />
      </div>
      <Card pad={false}>
        <Table
          loading={list.loading}
          rows={list.data?.items}
          rowKey={(e) => e.id}
          onRow={can("admin") ? (e) => setEdit({ open: true, e }) : undefined}
          empty={<Empty icon={<Users className="size-5" />} title="Nobody here yet" />}
          columns={[
            {
              key: "n",
              header: "Name",
              cell: (e) => (
                <span className="flex items-center gap-2.5">
                  <Avatar name={`${e.first_name} ${e.last_name}`} size={30} />
                  <span>
                    <span className="block font-medium">
                      {e.first_name} {e.last_name}
                    </span>
                    <span className="block text-[12px] text-muted">{e.job_title}</span>
                  </span>
                </span>
              ),
            },
            { key: "d", header: "Department", hide: "md", cell: (e) => e.department || <span className="text-faint">—</span> },
            { key: "m", header: "Reports to", hide: "lg", cell: (e) => <span className="text-ink-2">{e.manager_name ?? "—"}</span> },
            { key: "t", header: "Type", hide: "lg", cell: (e) => <span className="text-muted">{label(e.employment_type)}</span> },
            { key: "s", header: "Started", hide: "md", cell: (e) => <span className="num text-muted">{date(e.start_date)}</span> },
            {
              key: "st",
              header: "Today",
              cell: (e) => (e.on_leave_today ? <Badge tone="warn">On leave</Badge> : e.user_id ? <Badge tone="brand">Has login</Badge> : <Badge>Staff</Badge>),
            },
            ...(can("admin")
              ? [{ key: "p", header: "Salary", align: "right" as const, hide: "sm" as const, cell: (e: Employee) => <span className="num">{e.monthly_salary != null ? money(e.monthly_salary, org.currency) : "—"}</span> }]
              : []),
          ]}
        />
      </Card>
      <EmployeeDrawer open={edit.open} employee={edit.e} onClose={() => setEdit({ open: false })} />
    </>
  );
}

function EmployeeDrawerBody({ open, onClose, employee }: { open: boolean; onClose: () => void; employee?: Employee | null }) {
  const { path, org, toast } = useOrg();
  const init = () => ({
    first_name: employee?.first_name ?? "",
    last_name: employee?.last_name ?? "",
    email: employee?.email ?? "",
    phone: employee?.phone ?? "",
    job_title: employee?.job_title ?? "",
    department: employee?.department ?? "",
    employment_type: employee?.employment_type ?? "full_time",
    status: employee?.status ?? "active",
    manager_id: employee?.manager_id ?? null,
    user_id: employee?.user_id ?? null,
    start_date: employee?.start_date ?? today(),
    monthly_salary: employee?.monthly_salary ?? 0,
    annual_leave_days: employee?.annual_leave_days ?? 20,
  });
  const [form, setForm] = useState(init);
  const save = useMutation(async () => {
    const body = { ...form, manager_id: form.manager_id ?? "", user_id: form.user_id ?? "" };
    if (employee) await api(path(`/people/employees/${employee.id}`), { method: "PATCH", body });
    else await api(path("/people/employees"), { body });
    invalidate(path("/people"));
    toast(employee ? "Record updated" : "Person added");
    onClose();
  });
  const f = save.error?.fields ?? {};
  const set = (k: keyof ReturnType<typeof init>) => (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => setForm({ ...form, [k]: e.target.value });
  return (
    <Drawer
      open={open}
      onClose={onClose}
      title={employee ? `${employee.first_name} ${employee.last_name}` : "Add person"}
      sub={employee?.job_title}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" onClick={() => save.run()} busy={save.busy}>
            Save
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        {save.error && !Object.keys(f).length && <ErrorNote error={save.error} />}
        <div className="grid grid-cols-2 gap-3">
          <Field label="First name" error={f.first_name}>
            <Input value={form.first_name} onChange={set("first_name")} autoFocus invalid={!!f.first_name} />
          </Field>
          <Field label="Last name">
            <Input value={form.last_name} onChange={set("last_name")} />
          </Field>
          <Field label="Email" error={f.email}>
            <Input type="email" value={form.email} onChange={set("email")} invalid={!!f.email} />
          </Field>
          <Field label="Phone">
            <Input value={form.phone} onChange={set("phone")} />
          </Field>
          <Field label="Job title">
            <Input value={form.job_title} onChange={set("job_title")} />
          </Field>
          <Field label="Department">
            <Input value={form.department} onChange={set("department")} />
          </Field>
          <Field label="Type">
            <Select value={form.employment_type} onChange={set("employment_type")}>
              <option value="full_time">Full time</option>
              <option value="part_time">Part time</option>
              <option value="contract">Contract</option>
              <option value="intern">Intern</option>
            </Select>
          </Field>
          <Field label="Start date" error={f.start_date}>
            <Input type="date" value={form.start_date} onChange={set("start_date")} />
          </Field>
          <Field label="Monthly salary" error={f.monthly_salary}>
            <MoneyInput value={form.monthly_salary} onChange={(v) => setForm({ ...form, monthly_salary: v })} currency={org.currency} />
          </Field>
          <Field label="Annual leave days" error={f.annual_leave_days}>
            <Input type="number" min={0} value={form.annual_leave_days} onChange={(e) => setForm({ ...form, annual_leave_days: Number(e.target.value) })} />
          </Field>
        </div>
        <Field label="Reports to" error={f.manager_id}>
          <EmployeePicker value={form.manager_id} onChange={(v) => setForm({ ...form, manager_id: v })} exclude={employee?.id} />
        </Field>
        <Field label="Oja login" error={f.user_id} hint="Link a team member so they can request leave and check in">
          <MemberSelect value={form.user_id} onChange={(v) => setForm({ ...form, user_id: v })} emptyLabel="No login" />
        </Field>
        {employee && (
          <Field label="Status">
            <Select value={form.status} onChange={set("status")}>
              <option value="active">Active</option>
              <option value="exited">Left the company</option>
            </Select>
          </Field>
        )}
      </div>
    </Drawer>
  );
}

const EmployeeDrawer = whenOpen(EmployeeDrawerBody);

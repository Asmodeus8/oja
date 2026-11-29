"use client";

import { useQuery, type List } from "@/lib/api";
import type { Account, Company, Contact, Deal, Employee, Project } from "@/lib/types";
import { useOrg } from "./shell";
import { Select } from "./ui";

type P = { value: string | null | undefined; onChange: (v: string | null) => void; invalid?: boolean; placeholder?: string; disabled?: boolean };

export function CompanyPicker({ value, onChange, invalid, placeholder = "No company", disabled }: P) {
  const { path } = useOrg();
  const q = useQuery<List<Company>>(path("/crm/companies?limit=200"));
  return (
    <Select value={value ?? ""} onChange={(e) => onChange(e.target.value || null)} invalid={invalid} disabled={disabled}>
      <option value="">{placeholder}</option>
      {q.data?.items.map((c) => (
        <option key={c.id} value={c.id}>
          {c.name}
        </option>
      ))}
    </Select>
  );
}

export function ContactPicker({ value, onChange, companyId, invalid, placeholder = "No contact" }: P & { companyId?: string | null }) {
  const { path } = useOrg();
  const q = useQuery<List<Contact>>(path(`/crm/contacts?limit=200${companyId ? `&company_id=${companyId}` : ""}`));
  return (
    <Select value={value ?? ""} onChange={(e) => onChange(e.target.value || null)} invalid={invalid}>
      <option value="">{placeholder}</option>
      {q.data?.items.map((c) => (
        <option key={c.id} value={c.id}>
          {c.first_name} {c.last_name}
          {!companyId && c.company_name ? ` · ${c.company_name}` : ""}
        </option>
      ))}
    </Select>
  );
}

export function DealPicker({ value, onChange, companyId, placeholder = "No deal" }: P & { companyId?: string | null }) {
  const { path } = useOrg();
  const q = useQuery<List<Deal>>(path(`/crm/deals?limit=200${companyId ? `&company_id=${companyId}` : ""}`));
  return (
    <Select value={value ?? ""} onChange={(e) => onChange(e.target.value || null)}>
      <option value="">{placeholder}</option>
      {q.data?.items.map((d) => (
        <option key={d.id} value={d.id}>
          {d.title}
        </option>
      ))}
    </Select>
  );
}

export function ProjectPicker({ value, onChange, invalid, placeholder = "Choose a project" }: P) {
  const { path } = useOrg();
  const q = useQuery<List<Project>>(path("/projects/?limit=200"));
  return (
    <Select value={value ?? ""} onChange={(e) => onChange(e.target.value || null)} invalid={invalid}>
      <option value="">{placeholder}</option>
      {q.data?.items.map((p) => (
        <option key={p.id} value={p.id}>
          {p.name}
        </option>
      ))}
    </Select>
  );
}

export function EmployeePicker({ value, onChange, invalid, placeholder = "None", exclude }: P & { exclude?: string }) {
  const { path } = useOrg();
  const q = useQuery<List<Employee>>(path("/people/employees"));
  return (
    <Select value={value ?? ""} onChange={(e) => onChange(e.target.value || null)} invalid={invalid}>
      <option value="">{placeholder}</option>
      {q.data?.items
        .filter((e) => e.id !== exclude)
        .map((e) => (
          <option key={e.id} value={e.id}>
            {e.first_name} {e.last_name}
          </option>
        ))}
    </Select>
  );
}

export function AccountPicker({ value, onChange, type, invalid, placeholder = "Choose an account" }: P & { type: string }) {
  const { path } = useOrg();
  const q = useQuery<List<Account>>(path("/books/accounts"));
  return (
    <Select value={value ?? ""} onChange={(e) => onChange(e.target.value || null)} invalid={invalid}>
      <option value="">{placeholder}</option>
      {q.data?.items
        .filter((a) => a.type === type && a.system_key !== "receivables")
        .map((a) => (
          <option key={a.id} value={a.id}>
            {a.code} · {a.name}
          </option>
        ))}
    </Select>
  );
}

"use client";

import { Plus, Receipt, Trash2 } from "lucide-react";
import { useSearchParams } from "next/navigation";
import { Suspense, useState } from "react";
import { MoneyInput } from "@/components/money-input";
import { AccountPicker } from "@/components/pickers";
import { useOrg } from "@/components/shell";
import { whenOpen, Button, Card, Drawer, Empty, ErrorNote, Field, Input, PageHeader, Pager, SearchInput, Table } from "@/components/ui";
import { api, invalidate, useMutation } from "@/lib/api";
import { date, money, today } from "@/lib/format";
import { useList } from "@/lib/use-list";
import type { Expense } from "@/lib/types";

function Expenses() {
  const { path, org, toast, can } = useOrg();
  const sp = useSearchParams();
  const list = useList<Expense>(path("/books/expenses"));
  const [open, setOpen] = useState(() => !!sp.get("new"));

  async function remove(e: Expense) {
    if (!confirm(`Remove the ${money(e.amount, org.currency)} expense to ${e.vendor}? A reversing entry is posted.`)) return;
    await api(path(`/books/expenses/${e.id}`), { method: "DELETE" });
    invalidate(path("/books"));
    toast("Expense removed");
  }

  return (
    <>
      <PageHeader
        title="Expenses"
        sub={list.data ? `${list.data.total} recorded` : undefined}
        actions={
          <>
            <SearchInput value={list.q} onChange={list.setQ} placeholder="Vendor or description" className="w-56" />
            <Button variant="primary" icon={<Plus className="size-4" />} onClick={() => setOpen(true)}>
              Record expense
            </Button>
          </>
        }
      />
      <Card pad={false}>
        <Table
          loading={list.loading}
          rows={list.data?.items}
          rowKey={(e) => e.id}
          empty={<Empty icon={<Receipt className="size-5" />} title="No expenses yet" />}
          columns={[
            { key: "d", header: "Date", cell: (e) => <span className="num text-muted">{date(e.date, true)}</span> },
            {
              key: "v",
              header: "Vendor",
              cell: (e) => (
                <span>
                  <span className="block">{e.vendor}</span>
                  {e.description && <span className="block text-[12px] text-muted">{e.description}</span>}
                </span>
              ),
            },
            { key: "c", header: "Category", hide: "md", cell: (e) => <span className="text-ink-2">{e.expense_account_name}</span> },
            { key: "p", header: "Paid from", hide: "lg", cell: (e) => <span className="text-muted">{e.paid_from_account_name}</span> },
            { key: "a", header: "Amount", align: "right", cell: (e) => <span className="num font-medium">{money(e.amount, org.currency)}</span> },
            {
              key: "x",
              header: "",
              className: "w-10",
              cell: (e) =>
                can("admin") ? (
                  <button onClick={() => remove(e)} className="rounded p-1 text-faint hover:text-bad" aria-label="Remove expense">
                    <Trash2 className="size-3.5" />
                  </button>
                ) : null,
            },
          ]}
        />
        {list.data && <Pager offset={list.offset} limit={list.limit} total={list.data.total} onChange={list.setOffset} />}
      </Card>
      <ExpenseDrawer open={open} onClose={() => setOpen(false)} />
    </>
  );
}

function ExpenseDrawerBody({ open, onClose }: { open: boolean; onClose: () => void }) {
  const { path, org, toast } = useOrg();
  const [form, setForm] = useState({ vendor: "", description: "", amount: 0, date: today(), expense_account_id: null as string | null, paid_from_account_id: null as string | null });
  const save = useMutation(async () => {
    await api(path("/books/expenses"), { body: { ...form, expense_account_id: form.expense_account_id ?? "", paid_from_account_id: form.paid_from_account_id ?? "" } });
    invalidate(path("/books"));
    toast("Expense recorded");
    onClose();
  });
  const f = save.error?.fields ?? {};
  return (
    <Drawer
      open={open}
      onClose={onClose}
      title="Record expense"
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" onClick={() => save.run()} busy={save.busy}>
            Record
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        {save.error && !Object.keys(f).length && <ErrorNote error={save.error} />}
        <Field label="Paid to" error={f.vendor}>
          <Input value={form.vendor} onChange={(e) => setForm({ ...form, vendor: e.target.value })} autoFocus invalid={!!f.vendor} placeholder="e.g. Total Energies" />
        </Field>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Amount" error={f.amount}>
            <MoneyInput value={form.amount} onChange={(v) => setForm({ ...form, amount: v })} currency={org.currency} invalid={!!f.amount} />
          </Field>
          <Field label="Date">
            <Input type="date" value={form.date} onChange={(e) => setForm({ ...form, date: e.target.value })} />
          </Field>
        </div>
        <Field label="Category" error={f.expense_account_id}>
          <AccountPicker type="expense" value={form.expense_account_id} onChange={(v) => setForm({ ...form, expense_account_id: v })} invalid={!!f.expense_account_id} />
        </Field>
        <Field label="Paid from" error={f.paid_from_account_id} hint="Defaults to Bank">
          <AccountPicker type="asset" value={form.paid_from_account_id} onChange={(v) => setForm({ ...form, paid_from_account_id: v })} placeholder="Bank" />
        </Field>
        <Field label="Description">
          <Input value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
        </Field>
      </div>
    </Drawer>
  );
}

export default function ExpensesPage() {
  return (
    <Suspense>
      <Expenses />
    </Suspense>
  );
}

const ExpenseDrawer = whenOpen(ExpenseDrawerBody);

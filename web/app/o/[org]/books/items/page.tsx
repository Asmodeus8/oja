"use client";

import { Package, Plus } from "lucide-react";
import { useState } from "react";
import { MoneyInput } from "@/components/money-input";
import { useOrg } from "@/components/shell";
import { whenOpen, Badge, Button, Card, Drawer, Empty, ErrorNote, Field, Input, PageHeader, SearchInput, Table, Textarea } from "@/components/ui";
import { api, invalidate, useMutation } from "@/lib/api";
import { money } from "@/lib/format";
import { useList } from "@/lib/use-list";
import type { Item } from "@/lib/types";

export default function Items() {
  const { path, org } = useOrg();
  const list = useList<Item>(path("/books/items"));
  const [edit, setEdit] = useState<{ open: boolean; item?: Item | null }>({ open: false });
  return (
    <>
      <PageHeader
        title="Items"
        sub="Products and services you sell, ready to drop onto quotes and invoices"
        actions={
          <>
            <SearchInput value={list.q} onChange={list.setQ} placeholder="Search items" className="w-56" />
            <Button variant="primary" icon={<Plus className="size-4" />} onClick={() => setEdit({ open: true, item: null })}>
              New item
            </Button>
          </>
        }
      />
      <Card pad={false}>
        <Table
          loading={list.loading}
          rows={list.data?.items}
          rowKey={(i) => i.id}
          onRow={(i) => setEdit({ open: true, item: i })}
          empty={<Empty icon={<Package className="size-5" />} title="No items yet" />}
          columns={[
            {
              key: "n",
              header: "Item",
              cell: (i) => (
                <span>
                  <span className="block font-medium">{i.name}</span>
                  {i.description && <span className="block text-[12px] text-muted">{i.description}</span>}
                </span>
              ),
            },
            { key: "t", header: "VAT", hide: "sm", cell: (i) => (i.taxable ? <Badge>{org.vat_rate_bp / 100}%</Badge> : <Badge tone="neutral">Exempt</Badge>) },
            { key: "p", header: "Price", align: "right", cell: (i) => <span className="num font-medium">{money(i.unit_price, org.currency)}</span> },
          ]}
        />
      </Card>
      <ItemDrawer open={edit.open} item={edit.item} onClose={() => setEdit({ open: false })} />
    </>
  );
}

function ItemDrawerBody({ open, onClose, item }: { open: boolean; onClose: () => void; item?: Item | null }) {
  const { path, org, toast } = useOrg();
  const [form, setForm] = useState({ name: item?.name ?? "", description: item?.description ?? "", unit_price: item?.unit_price ?? 0, taxable: item?.taxable ?? true });
  const save = useMutation(async (archive?: boolean) => {
    const body = archive ? { archived: true } : form;
    if (item) await api(path(`/books/items/${item.id}`), { method: "PATCH", body });
    else await api(path("/books/items"), { body });
    invalidate(path("/books/items"));
    toast(archive ? "Item archived" : item ? "Item updated" : "Item added");
    onClose();
  });
  const f = save.error?.fields ?? {};
  return (
    <Drawer
      open={open}
      onClose={onClose}
      title={item ? "Edit item" : "New item"}
      footer={
        <>
          {item && (
            <Button variant="ghost" className="mr-auto" onClick={() => save.run(true)}>
              Archive
            </Button>
          )}
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" onClick={() => save.run()} busy={save.busy}>
            Save
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        {save.error && !Object.keys(f).length && <ErrorNote error={save.error} />}
        <Field label="Name" error={f.name}>
          <Input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} autoFocus invalid={!!f.name} />
        </Field>
        <Field label="Description">
          <Textarea value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} className="min-h-16" />
        </Field>
        <Field label="Unit price" error={f.unit_price}>
          <MoneyInput value={form.unit_price} onChange={(v) => setForm({ ...form, unit_price: v })} currency={org.currency} />
        </Field>
        <label className="flex items-center gap-2 text-[13.5px]">
          <input type="checkbox" checked={form.taxable} onChange={(e) => setForm({ ...form, taxable: e.target.checked })} className="size-4 accent-brand" />
          Charge VAT ({org.vat_rate_bp / 100}%)
        </label>
      </div>
    </Drawer>
  );
}

const ItemDrawer = whenOpen(ItemDrawerBody);

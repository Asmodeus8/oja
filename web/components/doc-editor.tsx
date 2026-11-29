"use client";

import { GripVertical, Plus, X } from "lucide-react";
import { useRouter } from "next/navigation";
import { useMemo, useState } from "react";
import { api, invalidate, useMutation, useQuery, type List } from "@/lib/api";
import { addDays, money, today } from "@/lib/format";
import type { Doc, Item } from "@/lib/types";
import { MoneyInput } from "./money-input";
import { CompanyPicker, ContactPicker, DealPicker } from "./pickers";
import { useOrg } from "./shell";
import { Button, Card, ErrorNote, Field, Input, Textarea, cx } from "./ui";

type Line = { key: number; item_id: string | null; description: string; quantity: number; unit_price: number; taxable: boolean };

let seq = 1;
const blank = (): Line => ({ key: seq++, item_id: null, description: "", quantity: 1, unit_price: 0, taxable: true });

function lineAmount(l: Line) {
  return Math.round(Math.round(l.quantity * 100) * l.unit_price / 100);
}

export function DocEditor({ kind, doc, defaults }: { kind: "invoice" | "quote"; doc?: Doc; defaults?: { company_id?: string | null; deal_id?: string | null } }) {
  const { path, href, org, toast } = useOrg();
  const router = useRouter();
  const items = useQuery<List<Item>>(path("/books/items?limit=200"));
  const [company, setCompany] = useState<string | null>(doc?.company_id ?? defaults?.company_id ?? null);
  const [contact, setContact] = useState<string | null>(doc?.contact_id ?? null);
  const [deal, setDeal] = useState<string | null>(doc?.deal_id ?? defaults?.deal_id ?? null);
  const [issue, setIssue] = useState(doc?.issue_date ?? today());
  const [due, setDue] = useState(doc?.due_date ?? addDays(today(), kind === "invoice" ? 14 : 30));
  const [notes, setNotes] = useState(doc?.notes ?? "");
  const [lines, setLines] = useState<Line[]>(() =>
    doc?.lines?.length ? doc.lines.map((l) => ({ key: seq++, item_id: l.item_id, description: l.description, quantity: l.quantity, unit_price: l.unit_price, taxable: l.taxable })) : [blank()],
  );

  const totals = useMemo(() => {
    const subtotal = lines.reduce((s, l) => s + lineAmount(l), 0);
    const taxable = lines.filter((l) => l.taxable).reduce((s, l) => s + lineAmount(l), 0);
    const tax = Math.round((taxable * org.vat_rate_bp) / 10000);
    return { subtotal, tax, total: subtotal + tax };
  }, [lines, org.vat_rate_bp]);

  const update = (key: number, patch: Partial<Line>) => setLines((ls) => ls.map((l) => (l.key === key ? { ...l, ...patch } : l)));

  function pickItem(key: number, id: string) {
    const it = items.data?.items.find((i) => i.id === id);
    if (!it) return update(key, { item_id: null });
    update(key, { item_id: it.id, description: it.name, unit_price: it.unit_price, taxable: it.taxable });
  }

  const save = useMutation(async (andSend: boolean) => {
    const body = {
      company_id: company,
      contact_id: contact,
      deal_id: deal,
      issue_date: issue,
      due_date: due,
      notes,
      lines: lines.filter((l) => l.description || l.item_id || l.unit_price).map(({ item_id, description, quantity, unit_price, taxable }) => ({ item_id, description, quantity, unit_price, taxable })),
    };
    const plural = `${kind}s`;
    const saved = doc
      ? await api<Doc>(path(`/books/${plural}/${doc.id}`), { method: "PATCH", body })
      : await api<Doc>(path(`/books/${plural}`), { body });
    if (andSend) await api(path(`/books/${plural}/${saved.id}/send`), { method: "POST" });
    invalidate(path("/books"));
    invalidate(path("/crm"));
    toast(andSend ? `${saved.number} sent` : `${saved.number} saved`);
    router.push(href(`/books/${plural}/${saved.id}`));
  });
  const f = save.error?.fields ?? {};
  const lineErr = (i: number) => f[`lines.${i}`];

  return (
    <div className="grid gap-4 xl:grid-cols-[1fr_300px]">
      <div className="space-y-4">
        <Card>
          <div className="grid gap-4 md:grid-cols-2">
            <Field label="Customer" error={f.company_id}>
              <CompanyPicker value={company} onChange={(v) => { setCompany(v); setContact(null); }} placeholder="Choose a customer" invalid={!!f.company_id} />
            </Field>
            <Field label="Attention">
              <ContactPicker value={contact} onChange={setContact} companyId={company} placeholder="Anyone at the company" />
            </Field>
            <div className="grid grid-cols-2 gap-3">
              <Field label={kind === "invoice" ? "Invoice date" : "Quote date"}>
                <Input type="date" value={issue} onChange={(e) => setIssue(e.target.value)} />
              </Field>
              <Field label={kind === "invoice" ? "Due date" : "Valid until"} error={f.due_date}>
                <Input type="date" value={due} onChange={(e) => setDue(e.target.value)} invalid={!!f.due_date} />
              </Field>
            </div>
            <Field label="Deal">
              <DealPicker value={deal} onChange={setDeal} companyId={company} />
            </Field>
          </div>
        </Card>

        <Card pad={false}>
          <div className="hidden grid-cols-[20px_minmax(0,1fr)_84px_150px_56px_130px_28px] gap-2 border-b border-line px-3 py-2 text-[11.5px] font-medium tracking-wide text-muted uppercase md:grid">
            <span />
            <span>Item or description</span>
            <span className="text-right">Qty</span>
            <span className="text-right">Price</span>
            <span className="text-center">VAT</span>
            <span className="text-right">Amount</span>
            <span />
          </div>
          {f.lines && <div className="px-4 pt-3"><ErrorNote error={{ message: f.lines }} /></div>}
          <div className="divide-y divide-line">
            {lines.map((l, i) => (
              <div key={l.key} className={cx("grid grid-cols-[20px_minmax(0,1fr)_28px] items-start gap-2 px-3 py-2.5 md:grid-cols-[20px_minmax(0,1fr)_84px_150px_56px_130px_28px]", lineErr(i) && "bg-bad-soft/40")}>
                <GripVertical className="mt-2 size-4 text-faint" />
                <div className="space-y-1.5">
                  <select
                    value={l.item_id ?? ""}
                    onChange={(e) => pickItem(l.key, e.target.value)}
                    className="h-7 w-full rounded border-0 bg-transparent px-0 text-[12.5px] text-muted focus:ring-0 focus:outline-none"
                  >
                    <option value="">Custom line</option>
                    {items.data?.items.map((it) => (
                      <option key={it.id} value={it.id}>
                        {it.name} · {money(it.unit_price, org.currency, { compact: true })}
                      </option>
                    ))}
                  </select>
                  <Input value={l.description} onChange={(e) => update(l.key, { description: e.target.value })} placeholder="Description" invalid={!!lineErr(i)} />
                  {lineErr(i) && <div className="text-[12px] text-bad">{lineErr(i)}</div>}
                </div>
                <button
                  onClick={() => setLines((ls) => (ls.length > 1 ? ls.filter((x) => x.key !== l.key) : [blank()]))}
                  className="mt-8 grid size-7 place-items-center rounded-md text-faint hover:bg-sunken hover:text-bad md:order-last"
                  aria-label="Remove line"
                >
                  <X className="size-3.5" />
                </button>
                <div className="col-span-2 col-start-2 grid grid-cols-[84px_1fr_56px] items-center gap-2 md:contents">
                  <Input
                    type="number"
                    min={0}
                    step="0.01"
                    value={l.quantity}
                    onChange={(e) => update(l.key, { quantity: Number(e.target.value) })}
                    className="num text-right md:mt-8.5"
                  />
                  <MoneyInput value={l.unit_price} onChange={(v) => update(l.key, { unit_price: v })} currency={org.currency} className="md:mt-8.5" />
                  <label className="flex h-8.5 items-center justify-center md:mt-8.5">
                    <input type="checkbox" checked={l.taxable} onChange={(e) => update(l.key, { taxable: e.target.checked })} className="size-4 accent-brand" />
                  </label>
                  <div className="num col-span-3 h-8.5 pt-2 text-right text-[13.5px] font-medium md:col-span-1 md:mt-8.5">{money(lineAmount(l), org.currency)}</div>
                </div>
              </div>
            ))}
          </div>
          <div className="border-t border-line px-3 py-2">
            <Button size="sm" variant="ghost" icon={<Plus className="size-3.5" />} onClick={() => setLines((ls) => [...ls, blank()])}>
              Add line
            </Button>
          </div>
        </Card>

        <Card>
          <Field label="Notes to the customer">
            <Textarea value={notes} onChange={(e) => setNotes(e.target.value)} placeholder="Payment details, terms or a thank-you" />
          </Field>
        </Card>
      </div>

      <div className="space-y-3 xl:sticky xl:top-6 xl:self-start">
        <Card>
          <dl className="num space-y-2 text-[13.5px]">
            <div className="flex justify-between">
              <dt className="text-muted">Subtotal</dt>
              <dd>{money(totals.subtotal, org.currency)}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-muted">VAT ({org.vat_rate_bp / 100}%)</dt>
              <dd>{money(totals.tax, org.currency)}</dd>
            </div>
            <div className="flex justify-between border-t border-line pt-2 text-[16px] font-semibold">
              <dt>Total</dt>
              <dd>{money(totals.total, org.currency)}</dd>
            </div>
          </dl>
        </Card>
        {save.error && !Object.keys(f).length && <ErrorNote error={save.error} />}
        {Object.keys(f).length > 0 && <ErrorNote error={{ message: "Fix the highlighted fields" }} />}
        <Button variant="primary" className="w-full" busy={save.busy} onClick={() => save.run(true)}>
          Save and mark sent
        </Button>
        <Button className="w-full" busy={save.busy} onClick={() => save.run(false)}>
          Save as draft
        </Button>
        {kind === "invoice" && (
          <p className="text-[12px] leading-relaxed text-muted">Sending posts the invoice to the ledger: receivables up, sales and VAT recorded. Drafts stay off the books.</p>
        )}
      </div>
    </div>
  );
}

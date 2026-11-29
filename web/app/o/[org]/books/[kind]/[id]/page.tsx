"use client";

import { Ban, Check, FileOutput, Pencil, Printer, Send, Trash2, Wallet, X } from "lucide-react";
import Link from "next/link";
import { notFound, useRouter } from "next/navigation";
import { use, useState } from "react";
import { DocStatus } from "@/components/books-ui";
import { MoneyInput } from "@/components/money-input";
import { AccountPicker } from "@/components/pickers";
import { useOrg } from "@/components/shell";
import { whenOpen, Button, Card, CardHeader, Drawer, ErrorNote, Field, Input, LinkButton, PageHeader, Select, Skeleton } from "@/components/ui";
import { api, invalidate, useMutation, useQuery } from "@/lib/api";
import { date, label, money, today } from "@/lib/format";
import type { Doc } from "@/lib/types";

export default function DocPage({ params }: { params: Promise<{ kind: string; id: string }> }) {
  const { kind, id } = use(params);
  const valid = kind === "invoices" || kind === "quotes";
  const { path, href, org, toast, can } = useOrg();
  const router = useRouter();
  const q = useQuery<Doc>(valid ? path(`/books/${kind}/${id}`) : null);
  const [paying, setPaying] = useState(false);
  const act = useMutation(async (action: string) => {
    if (action === "void" && !confirm("Void this invoice? A reversing entry is posted to the ledger.")) return;
    if (action === "delete") {
      if (!confirm("Delete this draft?")) return;
      await api(path(`/books/${kind}/${id}`), { method: "DELETE" });
      invalidate(path("/books"));
      toast("Draft deleted");
      router.push(href(`/books/${kind}`));
      return;
    }
    if (action === "convert") {
      const inv = await api<Doc>(path(`/books/quotes/${id}/convert`), { method: "POST" });
      invalidate(path("/books"));
      toast(`${inv.number} created from quote`);
      router.push(href(`/books/invoices/${inv.id}`));
      return;
    }
    await api(path(`/books/${kind}/${id}/${action}`), { method: "POST" });
    invalidate(path("/books"));
    invalidate(path("/crm"));
    toast({ send: "Marked as sent", accept: "Quote accepted", decline: "Quote declined", void: "Invoice voided" }[action] ?? "Done");
  });
  const removePayment = useMutation(async (pid: string) => {
    if (!confirm("Remove this payment? A reversing entry is posted.")) return;
    await api(path(`/books/invoices/${id}/payments/${pid}`), { method: "DELETE" });
    invalidate(path("/books"));
    toast("Payment removed");
  });

  if (!valid) notFound();
  const d = q.data;
  if (!d) return <Skeleton className="h-96" />;
  const isInv = d.kind === "invoice";

  return (
    <>
      <div className="no-print">
        <PageHeader
          back={{ href: href(`/books/${kind}`), label: isInv ? "Invoices" : "Quotes" }}
          title={
            <span className="flex items-center gap-3">
              <span className="num">{d.number}</span>
              <DocStatus doc={d} />
            </span>
          }
          sub={
            <Link href={href(`/crm/companies/${d.company_id}`)} className="hover:text-brand">
              {d.company_name}
            </Link>
          }
          actions={
            <>
              {d.status === "draft" && (
                <>
                  <Button variant="ghost" icon={<Trash2 className="size-3.5" />} onClick={() => act.run("delete")} aria-label="Delete draft" />
                  <LinkButton href={href(`/books/${kind}/${id}/edit`)} icon={<Pencil className="size-3.5" />}>
                    Edit
                  </LinkButton>
                </>
              )}
              <Button icon={<Printer className="size-3.5" />} onClick={() => window.print()}>
                Print or PDF
              </Button>
              {isInv && (d.status === "draft" || d.status === "sent") && d.amount_paid === 0 && can("admin") && (
                <Button icon={<Ban className="size-3.5" />} onClick={() => act.run("void")} busy={act.busy}>
                  Void
                </Button>
              )}
              {!isInv && ["draft", "sent"].includes(d.status) && (
                <>
                  <Button icon={<X className="size-3.5" />} onClick={() => act.run("decline")} busy={act.busy}>
                    Declined
                  </Button>
                  <Button icon={<Check className="size-3.5" />} onClick={() => act.run("accept")} busy={act.busy}>
                    Accepted
                  </Button>
                </>
              )}
              {!isInv && ["draft", "sent", "accepted"].includes(d.status) && (
                <Button variant="primary" icon={<FileOutput className="size-3.5" />} onClick={() => act.run("convert")} busy={act.busy}>
                  Convert to invoice
                </Button>
              )}
              {d.status === "draft" && (
                <Button variant={isInv ? "primary" : "secondary"} icon={<Send className="size-3.5" />} onClick={() => act.run("send")} busy={act.busy}>
                  Mark sent
                </Button>
              )}
              {isInv && (d.status === "sent" || d.status === "partial") && (
                <Button variant="primary" icon={<Wallet className="size-3.5" />} onClick={() => setPaying(true)}>
                  Record payment
                </Button>
              )}
            </>
          }
        />
        <ErrorNote error={act.error} />
      </div>

      <div className="grid gap-4 xl:grid-cols-[1fr_320px]">
        <Card className="print-sheet mx-auto w-full max-w-[860px] p-8 sm:p-12">
          <div className="flex flex-wrap items-start justify-between gap-6">
            <div>
              <div className="flex items-center gap-2.5">
                <span className="grid size-9 place-items-center rounded-lg bg-brand text-[15px] font-bold text-white">{org.name[0]}</span>
                <span className="text-[16px] font-semibold">{org.name}</span>
              </div>
              <div className="mt-3 space-y-0.5 text-[12.5px] whitespace-pre-line text-muted">
                {[org.address, org.email, org.phone].filter(Boolean).join("\n")}
              </div>
            </div>
            <div className="text-right">
              <div className="text-[26px] font-semibold tracking-tight">{isInv ? "Invoice" : "Quote"}</div>
              <div className="num text-[13px] text-muted">{d.number}</div>
            </div>
          </div>

          <div className="mt-10 grid gap-6 text-[13px] sm:grid-cols-3">
            <div>
              <div className="text-[11.5px] font-medium tracking-wide text-muted uppercase">Bill to</div>
              <div className="mt-1 font-medium">{d.company_name}</div>
              {d.contact_name && <div className="text-ink-2">Attn: {d.contact_name}</div>}
            </div>
            <div>
              <div className="text-[11.5px] font-medium tracking-wide text-muted uppercase">{isInv ? "Invoice date" : "Date"}</div>
              <div className="mt-1">{date(d.issue_date)}</div>
            </div>
            <div>
              <div className="text-[11.5px] font-medium tracking-wide text-muted uppercase">{isInv ? "Due" : "Valid until"}</div>
              <div className={d.overdue ? "mt-1 font-medium text-bad" : "mt-1"}>{date(d.due_date)}</div>
            </div>
          </div>

          <table className="mt-10 w-full text-[13px]">
            <thead>
              <tr className="border-b border-ink/80 text-left text-[11.5px] tracking-wide text-muted uppercase">
                <th className="pb-2 font-medium">Description</th>
                <th className="pb-2 text-right font-medium">Qty</th>
                <th className="pb-2 text-right font-medium">Price</th>
                <th className="pb-2 text-right font-medium">Amount</th>
              </tr>
            </thead>
            <tbody className="num divide-y divide-line">
              {d.lines?.map((l) => (
                <tr key={l.id}>
                  <td className="py-2.5 pr-4">
                    {l.description}
                    {!l.taxable && <span className="ml-1.5 text-[11px] text-muted">(no VAT)</span>}
                  </td>
                  <td className="py-2.5 text-right">{l.quantity.toLocaleString("en-NG")}</td>
                  <td className="py-2.5 text-right">{money(l.unit_price, org.currency)}</td>
                  <td className="py-2.5 text-right">{money(l.amount, org.currency)}</td>
                </tr>
              ))}
            </tbody>
          </table>

          <div className="mt-6 flex justify-end">
            <dl className="num w-full max-w-72 space-y-1.5 text-[13px]">
              <div className="flex justify-between">
                <dt className="text-muted">Subtotal</dt>
                <dd>{money(d.subtotal, org.currency)}</dd>
              </div>
              <div className="flex justify-between">
                <dt className="text-muted">VAT ({org.vat_rate_bp / 100}%)</dt>
                <dd>{money(d.tax, org.currency)}</dd>
              </div>
              <div className="flex justify-between border-t border-ink/80 pt-2 text-[15px] font-semibold">
                <dt>Total</dt>
                <dd>{money(d.total, org.currency)}</dd>
              </div>
              {isInv && d.amount_paid > 0 && (
                <>
                  <div className="flex justify-between text-good">
                    <dt>Paid</dt>
                    <dd>−{money(d.amount_paid, org.currency)}</dd>
                  </div>
                  <div className="flex justify-between rounded-md bg-sunken px-2 py-1.5 font-semibold">
                    <dt>Balance due</dt>
                    <dd>{money(d.balance, org.currency)}</dd>
                  </div>
                </>
              )}
            </dl>
          </div>
          {d.notes && <p className="mt-10 border-t border-line pt-4 text-[12.5px] whitespace-pre-line text-ink-2">{d.notes}</p>}
        </Card>

        <div className="no-print space-y-4">
          {isInv && (
            <Card pad={false}>
              <CardHeader title="Payments" sub={d.payments?.length ? `${money(d.amount_paid, org.currency)} received` : undefined} />
              {d.payments?.length ? (
                <ul className="divide-y divide-line">
                  {d.payments.map((p) => (
                    <li key={p.id} className="group flex items-start gap-3 px-4 py-2.5 text-[13px]">
                      <div className="min-w-0 flex-1">
                        <div className="num font-medium">{money(p.amount, org.currency)}</div>
                        <div className="text-[12px] text-muted">
                          {date(p.date, true)} · {label(p.method)} · {p.deposit_account_name}
                          {p.reference && ` · ${p.reference}`}
                        </div>
                      </div>
                      {can("admin") && (
                        <button onClick={() => removePayment.run(p.id)} className="rounded p-1 text-faint opacity-0 group-hover:opacity-100 hover:text-bad" aria-label="Remove payment">
                          <Trash2 className="size-3.5" />
                        </button>
                      )}
                    </li>
                  ))}
                </ul>
              ) : (
                <p className="px-4 py-4 text-[13px] text-muted">{d.status === "draft" ? "Mark the invoice sent to start collecting." : "No payments yet."}</p>
              )}
            </Card>
          )}
          {d.quote_id && (
            <Card>
              <div className="text-[13px] text-muted">
                Created from{" "}
                <Link href={href(`/books/quotes/${d.quote_id}`)} className="font-medium text-brand hover:underline">
                  the quote
                </Link>
              </div>
            </Card>
          )}
          {d.deal_id && (
            <Card>
              <div className="text-[13px] text-muted">
                Linked to{" "}
                <Link href={href(`/crm/deals/${d.deal_id}`)} className="font-medium text-brand hover:underline">
                  a deal in the pipeline
                </Link>
              </div>
            </Card>
          )}
        </div>
      </div>
      {isInv && <PaymentDrawer open={paying} onClose={() => setPaying(false)} doc={d} />}
    </>
  );
}

function PaymentDrawerBody({ open, onClose, doc }: { open: boolean; onClose: () => void; doc: Doc }) {
  const { path, org, toast } = useOrg();
  const [amount, setAmount] = useState(doc.balance);
  const [dateV, setDate] = useState(today());
  const [method, setMethod] = useState("bank_transfer");
  const [account, setAccount] = useState<string | null>(null);
  const [ref, setRef] = useState("");
  const save = useMutation(async () => {
    await api(path(`/books/invoices/${doc.id}/payments`), { body: { amount, date: dateV, method, reference: ref, deposit_account_id: account ?? "" } });
    invalidate(path("/books"));
    toast("Payment recorded");
    onClose();
  });
  const f = save.error?.fields ?? {};
  return (
    <Drawer
      open={open}
      onClose={onClose}
      title="Record payment"
      sub={`${doc.number} · ${money(doc.balance, org.currency)} due`}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" onClick={() => save.run()} busy={save.busy}>
            Record payment
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        {save.error && !Object.keys(f).length && <ErrorNote error={save.error} />}
        <Field label="Amount" error={f.amount}>
          <MoneyInput value={amount} onChange={setAmount} currency={org.currency} invalid={!!f.amount} autoFocus />
        </Field>
        <div className="flex gap-2">
          <Button size="sm" onClick={() => setAmount(doc.balance)}>
            Full balance
          </Button>
          <Button size="sm" onClick={() => setAmount(Math.round(doc.balance / 2))}>
            Half
          </Button>
        </div>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Date">
            <Input type="date" value={dateV} onChange={(e) => setDate(e.target.value)} />
          </Field>
          <Field label="Method" error={f.method}>
            <Select value={method} onChange={(e) => setMethod(e.target.value)}>
              <option value="bank_transfer">Bank transfer</option>
              <option value="pos">POS</option>
              <option value="card">Card</option>
              <option value="cash">Cash</option>
              <option value="other">Other</option>
            </Select>
          </Field>
        </div>
        <Field label="Deposit to" error={f.deposit_account_id} hint="Defaults to Bank, or Cash on hand for cash">
          <AccountPicker type="asset" value={account} onChange={setAccount} placeholder="Automatic" />
        </Field>
        <Field label="Reference">
          <Input value={ref} onChange={(e) => setRef(e.target.value)} placeholder="Transfer or receipt number" />
        </Field>
      </div>
    </Drawer>
  );
}

const PaymentDrawer = whenOpen(PaymentDrawerBody);

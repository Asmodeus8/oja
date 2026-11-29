"use client";

import { FileText, Headset, Mail, Pencil, Phone, Plus, Trash2 } from "lucide-react";
import { useRouter } from "next/navigation";
import { use, useState } from "react";
import { ActivityTimeline } from "@/components/activity-list";
import { DocStatus } from "@/components/books-ui";
import { CompanyDrawer, ContactDrawer, DealDrawer } from "@/components/crm-forms";
import { useOrg } from "@/components/shell";
import { Badge, Button, Card, CardHeader, KV, LinkButton, PageHeader, Person, Skeleton, Stat, Table, Tabs } from "@/components/ui";
import { api, invalidate, useQuery, type List } from "@/lib/api";
import { date, money, relative } from "@/lib/format";
import type { Company, Contact, Deal, Doc, Ticket } from "@/lib/types";

export default function CompanyPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const router = useRouter();
  const { path, href, org, toast } = useOrg();
  const company = useQuery<Company>(path(`/crm/companies/${id}`));
  const contacts = useQuery<List<Contact>>(path(`/crm/contacts?company_id=${id}&limit=100`));
  const deals = useQuery<List<Deal>>(path(`/crm/deals?company_id=${id}`));
  const invoices = useQuery<List<Doc>>(path(`/books/invoices?company_id=${id}&limit=100`));
  const quotes = useQuery<List<Doc>>(path(`/books/quotes?company_id=${id}&limit=100`));
  const tickets = useQuery<List<Ticket>>(path(`/desk/tickets?company_id=${id}&limit=50`));
  const [tab, setTab] = useState<"deals" | "invoices" | "quotes" | "tickets">("deals");
  const [drawer, setDrawer] = useState<"company" | "contact" | "deal" | null>(null);
  const [contact, setContact] = useState<Contact | null>(null);
  const c = company.data;
  if (!c) return <Skeleton className="h-40" />;

  const inv = invoices.data?.items ?? [];
  const billed = inv.filter((d) => d.status !== "draft" && d.status !== "void").reduce((s, d) => s + d.total, 0);
  const owed = inv.filter((d) => d.status === "sent" || d.status === "partial").reduce((s, d) => s + d.balance, 0);
  const late = inv.filter((d) => d.overdue).reduce((s, d) => s + d.balance, 0);

  async function remove() {
    if (!confirm(`Delete ${c!.name}? Contacts stay but lose their company.`)) return;
    try {
      await api(path(`/crm/companies/${id}`), { method: "DELETE" });
      invalidate(path("/crm"));
      toast("Company deleted");
      router.push(href("/crm/companies"));
    } catch (e) {
      toast((e as Error).message, "bad");
    }
  }

  return (
    <>
      <PageHeader
        back={{ href: href("/crm/companies"), label: "Companies" }}
        title={c.name}
        sub={[c.industry, c.address].filter(Boolean).join(" · ") || undefined}
        actions={
          <>
            <LinkButton href={href(`/books/invoices/new?company_id=${id}`)} icon={<FileText className="size-3.5" />}>
              New invoice
            </LinkButton>
            <LinkButton href={href(`/desk?new=1&company_id=${id}`)} icon={<Headset className="size-3.5" />}>
              New ticket
            </LinkButton>
            <Button icon={<Pencil className="size-3.5" />} onClick={() => setDrawer("company")}>
              Edit
            </Button>
            <Button variant="ghost" icon={<Trash2 className="size-3.5" />} onClick={remove} aria-label="Delete company" />
          </>
        }
      />

      <div className="mb-4 grid grid-cols-2 gap-3 lg:grid-cols-4">
        <Stat label="Billed to date" value={money(billed, org.currency, { compact: true })} />
        <Stat label="Outstanding" value={money(owed, org.currency, { compact: true })} sub={late ? <span className="text-bad">{money(late, org.currency, { compact: true })} overdue</span> : "Nothing overdue"} />
        <Stat label="Open deals" value={c.open_deals} sub={money((deals.data?.items ?? []).filter((d) => d.stage_kind === "open").reduce((s, d) => s + d.amount, 0), org.currency, { compact: true })} />
        <Stat label="Open tickets" value={(tickets.data?.items ?? []).filter((t) => t.status === "open" || t.status === "pending").length} />
      </div>

      <div className="grid gap-4 xl:grid-cols-[320px_1fr_380px]">
        <div className="space-y-4">
          <Card>
            <KV
              items={[
                ["Email", c.email && <a href={`mailto:${c.email}`} className="text-brand hover:underline">{c.email}</a>],
                ["Phone", c.phone],
                ["Website", c.website],
                ["Owner", <Person key="o" name={c.owner_name} />],
                ["Customer since", date(c.created_at)],
              ]}
            />
          </Card>
          <Card pad={false}>
            <CardHeader
              title="Contacts"
              action={
                <Button size="sm" icon={<Plus className="size-3.5" />} onClick={() => { setContact(null); setDrawer("contact"); }}>
                  Add
                </Button>
              }
            />
            <ul className="divide-y divide-line">
              {contacts.data?.items.map((p) => (
                <li key={p.id}>
                  <button onClick={() => { setContact(p); setDrawer("contact"); }} className="flex w-full items-start gap-3 px-4 py-2.5 text-left hover:bg-[#fafaf7]">
                    <Person name={`${p.first_name} ${p.last_name}`} sub={p.title} />
                    <span className="ml-auto flex gap-1 pt-0.5 text-muted">
                      {p.email && <Mail className="size-3.5" />}
                      {p.phone && <Phone className="size-3.5" />}
                    </span>
                  </button>
                </li>
              ))}
              {contacts.data?.items.length === 0 && <li className="px-4 py-4 text-[13px] text-muted">No contacts yet.</li>}
            </ul>
          </Card>
        </div>

        <Card pad={false} className="min-w-0">
          <div className="flex items-center justify-between gap-3 border-b border-line px-4 py-2.5">
            <Tabs
              value={tab}
              onChange={setTab}
              items={[
                { value: "deals", label: "Deals", count: deals.data?.total },
                { value: "invoices", label: "Invoices", count: invoices.data?.total },
                { value: "quotes", label: "Quotes", count: quotes.data?.total },
                { value: "tickets", label: "Tickets", count: tickets.data?.total },
              ]}
            />
            {tab === "deals" && (
              <Button size="sm" icon={<Plus className="size-3.5" />} onClick={() => setDrawer("deal")}>
                Deal
              </Button>
            )}
          </div>
          {tab === "deals" && (
            <Table
              rows={deals.data?.items}
              loading={deals.loading}
              rowKey={(d) => d.id}
              rowHref={(d) => href(`/crm/deals/${d.id}`)}
              columns={[
                { key: "t", header: "Deal", cell: (d) => d.title },
                { key: "s", header: "Stage", cell: (d) => <Badge tone={d.stage_kind === "won" ? "good" : d.stage_kind === "lost" ? "neutral" : "brand"}>{d.stage_name}</Badge> },
                { key: "a", header: "Value", align: "right", cell: (d) => <span className="num">{money(d.amount, org.currency)}</span> },
              ]}
            />
          )}
          {(tab === "invoices" || tab === "quotes") && (
            <Table
              rows={(tab === "invoices" ? invoices : quotes).data?.items}
              rowKey={(d) => d.id}
              rowHref={(d) => href(`/books/${tab}/${d.id}`)}
              columns={[
                { key: "n", header: "Number", cell: (d) => d.number },
                { key: "d", header: "Date", cell: (d) => <span className="text-muted">{date(d.issue_date, true)}</span> },
                { key: "s", header: "Status", cell: (d) => <DocStatus doc={d} /> },
                { key: "t", header: tab === "invoices" ? "Balance" : "Total", align: "right", cell: (d) => <span className="num">{money(tab === "invoices" ? d.balance : d.total, org.currency)}</span> },
              ]}
            />
          )}
          {tab === "tickets" && (
            <Table
              rows={tickets.data?.items}
              rowKey={(t) => t.id}
              rowHref={(t) => href(`/desk/${t.id}`)}
              columns={[
                { key: "s", header: "Subject", cell: (t) => t.subject },
                { key: "st", header: "Status", cell: (t) => <Badge tone={t.status === "open" ? "info" : t.status === "pending" ? "warn" : "good"}>{t.status}</Badge> },
                { key: "u", header: "Updated", align: "right", cell: (t) => <span className="text-muted">{relative(t.last_activity_at)}</span> },
              ]}
            />
          )}
        </Card>

        <ActivityTimeline filter={`company_id=${id}`} defaults={{ company_id: id }} />
      </div>

      <CompanyDrawer open={drawer === "company"} onClose={() => setDrawer(null)} company={c} />
      <ContactDrawer open={drawer === "contact"} onClose={() => setDrawer(null)} contact={contact} companyId={id} />
      <DealDrawer open={drawer === "deal"} onClose={() => setDrawer(null)} defaults={{ company_id: id }} />
    </>
  );
}

"use client";

import { useRouter } from "next/navigation";
import { Building2, Plus } from "lucide-react";
import { useState } from "react";
import { CompanyDrawer } from "@/components/crm-forms";
import { useOrg } from "@/components/shell";
import { Avatar, Button, Card, Empty, PageHeader, Pager, SearchInput, Table } from "@/components/ui";
import { useList } from "@/lib/use-list";
import type { Company } from "@/lib/types";

export default function Companies() {
  const router = useRouter();
  const { path, href } = useOrg();
  const list = useList<Company>(path("/crm/companies"));
  const [open, setOpen] = useState(false);
  return (
    <>
      <PageHeader
        title="Companies"
        sub={list.data ? `${list.data.total} accounts` : undefined}
        actions={
          <>
            <SearchInput value={list.q} onChange={list.setQ} placeholder="Search companies" className="w-60" />
            <Button variant="primary" icon={<Plus className="size-4" />} onClick={() => setOpen(true)}>
              New company
            </Button>
          </>
        }
      />
      <Card pad={false}>
        <Table
          loading={list.loading}
          rows={list.data?.items}
          rowKey={(c) => c.id}
          rowHref={(c) => href(`/crm/companies/${c.id}`)}
          empty={
            <Empty icon={<Building2 className="size-5" />} title={list.q ? "No matches" : "No companies yet"} action={!list.q && <Button onClick={() => setOpen(true)}>Add your first company</Button>}>
              {!list.q && "Companies are the customers you sell to, bill and support."}
            </Empty>
          }
          columns={[
            {
              key: "name",
              header: "Company",
              cell: (c) => (
                <span className="flex items-center gap-2.5">
                  <span className="grid size-7 shrink-0 place-items-center rounded-md bg-sunken text-[12px] font-semibold text-ink-2">{c.name[0]}</span>
                  <span>{c.name}</span>
                </span>
              ),
            },
            { key: "industry", header: "Industry", cell: (c) => c.industry || <span className="text-faint">—</span>, hide: "md" },
            { key: "phone", header: "Phone", cell: (c) => <span className="text-ink-2">{c.phone || "—"}</span>, hide: "lg" },
            { key: "contacts", header: "Contacts", align: "right", cell: (c) => <span className="num">{c.contacts}</span>, hide: "sm" },
            { key: "deals", header: "Open deals", align: "right", cell: (c) => <span className="num">{c.open_deals}</span>, hide: "sm" },
            { key: "owner", header: "Owner", cell: (c) => <Avatar name={c.owner_name} size={22} />, hide: "md" },
          ]}
        />
        {list.data && <Pager offset={list.offset} limit={list.limit} total={list.data.total} onChange={list.setOffset} />}
      </Card>
      <CompanyDrawer open={open} onClose={() => setOpen(false)} onSaved={(c) => router.push(href(`/crm/companies/${c.id}`))} />
    </>
  );
}

"use client";

import { Plus, UserRound } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import { ContactDrawer } from "@/components/crm-forms";
import { useOrg } from "@/components/shell";
import { Avatar, Button, Card, Empty, PageHeader, Pager, Person, SearchInput, Table } from "@/components/ui";
import { useList } from "@/lib/use-list";
import type { Contact } from "@/lib/types";

export default function Contacts() {
  const { path, href } = useOrg();
  const list = useList<Contact>(path("/crm/contacts"));
  const [edit, setEdit] = useState<{ open: boolean; c?: Contact | null }>({ open: false });
  return (
    <>
      <PageHeader
        title="Contacts"
        sub={list.data ? `${list.data.total} people` : undefined}
        actions={
          <>
            <SearchInput value={list.q} onChange={list.setQ} placeholder="Name, email or phone" className="w-60" />
            <Button variant="primary" icon={<Plus className="size-4" />} onClick={() => setEdit({ open: true, c: null })}>
              New contact
            </Button>
          </>
        }
      />
      <Card pad={false}>
        <Table
          loading={list.loading}
          rows={list.data?.items}
          rowKey={(c) => c.id}
          onRow={(c) => setEdit({ open: true, c })}
          empty={<Empty icon={<UserRound className="size-5" />} title={list.q ? "No matches" : "No contacts yet"} />}
          columns={[
            { key: "name", header: "Name", cell: (c) => <Person name={`${c.first_name} ${c.last_name}`} sub={c.title} /> },
            {
              key: "company",
              header: "Company",
              cell: (c) =>
                c.company_id ? (
                  <Link href={href(`/crm/companies/${c.company_id}`)} onClick={(e) => e.stopPropagation()} className="hover:text-brand">
                    {c.company_name}
                  </Link>
                ) : (
                  <span className="text-faint">—</span>
                ),
              hide: "md",
            },
            { key: "email", header: "Email", cell: (c) => <span className="text-ink-2">{c.email || "—"}</span>, hide: "lg" },
            { key: "phone", header: "Phone", cell: (c) => <span className="num text-ink-2">{c.phone || "—"}</span>, hide: "sm" },
            { key: "owner", header: "Owner", cell: (c) => <Avatar name={c.owner_name} size={22} />, hide: "md" },
          ]}
        />
        {list.data && <Pager offset={list.offset} limit={list.limit} total={list.data.total} onChange={list.setOffset} />}
      </Card>
      <ContactDrawer open={edit.open} contact={edit.c} onClose={() => setEdit({ open: false })} />
    </>
  );
}

"use client";

import { Check, Plus } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import { ActivityDrawer, activityIcons } from "@/components/crm-forms";
import { useOrg } from "@/components/shell";
import { Avatar, Button, Card, Empty, PageHeader, Pager, Table, Tabs, cx } from "@/components/ui";
import { api, invalidate } from "@/lib/api";
import { dateTime, label, relative } from "@/lib/format";
import { useList } from "@/lib/use-list";
import type { Activity } from "@/lib/types";

export default function Activities() {
  const { path, href, toast } = useOrg();
  const [state, setState] = useState<"open" | "overdue" | "done">("open");
  const [mine, setMine] = useState<"mine" | "all">("mine");
  const list = useList<Activity>(path("/crm/activities"), { state, mine: mine === "mine" ? "true" : undefined });
  const [edit, setEdit] = useState<{ open: boolean; a?: Activity | null }>({ open: false });

  async function toggle(a: Activity) {
    await api(path(`/crm/activities/${a.id}`), { method: "PATCH", body: { done: !a.done_at } });
    invalidate(path("/crm"));
    toast(a.done_at ? "Reopened" : "Marked done");
  }

  return (
    <>
      <PageHeader
        title="Activities"
        actions={
          <>
            <Tabs value={mine} onChange={setMine} items={[{ value: "mine", label: "Mine" }, { value: "all", label: "Everyone" }]} />
            <Tabs value={state} onChange={setState} items={[{ value: "open", label: "To do" }, { value: "overdue", label: "Overdue" }, { value: "done", label: "Done" }]} />
            <Button variant="primary" icon={<Plus className="size-4" />} onClick={() => setEdit({ open: true, a: null })}>
              Log activity
            </Button>
          </>
        }
      />
      <Card pad={false}>
        <Table
          loading={list.loading}
          rows={list.data?.items}
          rowKey={(a) => a.id}
          onRow={(a) => setEdit({ open: true, a })}
          empty={<Empty title={state === "done" ? "Nothing completed yet" : "Nothing to follow up"} />}
          columns={[
            {
              key: "done",
              header: "",
              className: "w-10 pr-0",
              cell: (a) =>
                a.kind === "note" ? null : (
                  <button
                    onClick={(e) => {
                      e.stopPropagation();
                      toggle(a);
                    }}
                    className={cx(
                      "grid size-5 place-items-center rounded-full border transition-colors",
                      a.done_at ? "border-good bg-good text-white" : "border-line-strong text-transparent hover:border-good hover:text-good",
                    )}
                    aria-label="Toggle done"
                  >
                    <Check className="size-3" strokeWidth={3} />
                  </button>
                ),
            },
            {
              key: "subject",
              header: "Activity",
              cell: (a) => {
                const Icon = activityIcons[a.kind];
                return (
                  <span className="flex items-center gap-2">
                    <Icon className="size-3.5 shrink-0 text-muted" />
                    <span className={cx(a.done_at && a.kind !== "note" && "text-muted line-through")}>{a.subject}</span>
                  </span>
                );
              },
            },
            {
              key: "link",
              header: "Related to",
              hide: "md",
              cell: (a) =>
                a.deal_id ? (
                  <Link href={href(`/crm/deals/${a.deal_id}`)} onClick={(e) => e.stopPropagation()} className="hover:text-brand">
                    {a.deal_title}
                  </Link>
                ) : a.company_id ? (
                  <Link href={href(`/crm/companies/${a.company_id}`)} onClick={(e) => e.stopPropagation()} className="hover:text-brand">
                    {a.company_name}
                  </Link>
                ) : (
                  <span className="text-faint">—</span>
                ),
            },
            { key: "kind", header: "Type", hide: "lg", cell: (a) => <span className="text-muted">{label(a.kind)}</span> },
            { key: "owner", header: "Owner", hide: "sm", cell: (a) => <Avatar name={a.owner_name} size={22} /> },
            {
              key: "due",
              header: "Due",
              align: "right",
              cell: (a) => (
                <span
                  title={dateTime(a.due_at)}
                  className={cx("num text-[13px]", !a.done_at && a.due_at && new Date(a.due_at) < new Date() ? "font-medium text-bad" : "text-muted")}
                >
                  {a.done_at ? relative(a.done_at) : relative(a.due_at)}
                </span>
              ),
            },
          ]}
        />
        {list.data && <Pager offset={list.offset} limit={list.limit} total={list.data.total} onChange={list.setOffset} />}
      </Card>
      <ActivityDrawer open={edit.open} activity={edit.a} onClose={() => setEdit({ open: false })} />
    </>
  );
}

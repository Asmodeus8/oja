"use client";

import { useRouter } from "next/navigation";
import { AlertCircle, CalendarDays, Clock, FolderKanban, Plus } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import { ProjectDrawer, projectTone } from "@/components/project-forms";
import { useOrg } from "@/components/shell";
import { Avatar, Badge, Button, Card, Empty, PageHeader, Progress, SearchInput, Skeleton, Tabs, cx } from "@/components/ui";
import { date, label, minutes, money } from "@/lib/format";
import { useList } from "@/lib/use-list";
import type { Project } from "@/lib/types";

export default function Projects() {
  const router = useRouter();
  const { path, href, org } = useOrg();
  const [status, setStatus] = useState("");
  const list = useList<Project>(path("/projects/"), { status }, 100);
  const [open, setOpen] = useState(false);

  return (
    <>
      <PageHeader
        title="Projects"
        sub={list.data ? `${list.data.total} projects` : undefined}
        actions={
          <>
            <SearchInput value={list.q} onChange={list.setQ} placeholder="Search projects" className="w-56" />
            <Button variant="primary" icon={<Plus className="size-4" />} onClick={() => setOpen(true)}>
              New project
            </Button>
          </>
        }
      />
      <div className="mb-4">
        <Tabs
          value={status}
          onChange={setStatus}
          items={[
            { value: "", label: "Current" },
            { value: "active", label: "Active" },
            { value: "on_hold", label: "On hold" },
            { value: "completed", label: "Completed" },
            { value: "archived", label: "Archived" },
          ]}
        />
      </div>
      {!list.data ? (
        <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} className="h-48" />
          ))}
        </div>
      ) : list.data.items.length === 0 ? (
        <Card>
          <Empty icon={<FolderKanban className="size-5" />} title="No projects here" action={<Button onClick={() => setOpen(true)}>Start a project</Button>}>
            Projects hold tasks, time logs and the customer they&apos;re for.
          </Empty>
        </Card>
      ) : (
        <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
          {list.data.items.map((p) => {
            const progress = p.tasks_total ? p.tasks_done / p.tasks_total : 0;
            const late = p.due_date && p.status === "active" && new Date(p.due_date) < new Date();
            return (
              <Link key={p.id} href={href(`/projects/${p.id}`)} className="group flex flex-col rounded-lg border border-line bg-surface p-4 transition hover:border-line-strong hover:shadow-[0_2px_10px_rgb(0_0_0/0.05)]">
                <div className="flex items-start justify-between gap-3">
                  <div className="min-w-0">
                    <h3 className="truncate text-[15px] font-semibold group-hover:text-brand">{p.name}</h3>
                    <p className="truncate text-[12.5px] text-muted">{p.company_name ?? "Internal"}</p>
                  </div>
                  <Badge tone={projectTone[p.status]}>{label(p.status)}</Badge>
                </div>
                {p.description && <p className="mt-2 line-clamp-2 text-[13px] text-ink-2">{p.description}</p>}
                <div className="mt-auto pt-4">
                  <div className="mb-1.5 flex justify-between text-[12px]">
                    <span className="text-muted">
                      {p.tasks_done} of {p.tasks_total} tasks
                    </span>
                    <span className="num font-medium">{Math.round(progress * 100)}%</span>
                  </div>
                  <Progress value={progress} tone={p.status === "completed" ? "good" : "brand"} />
                  <div className="mt-3 flex items-center gap-3 text-[12px] text-muted">
                    <span className={cx("inline-flex items-center gap-1", late && "font-medium text-bad")}>
                      <CalendarDays className="size-3.5" />
                      {p.due_date ? date(p.due_date, true) : "No due date"}
                    </span>
                    <span className="inline-flex items-center gap-1">
                      <Clock className="size-3.5" />
                      {minutes(p.minutes_logged)}
                    </span>
                    {p.tasks_overdue > 0 && (
                      <span className="inline-flex items-center gap-1 text-bad">
                        <AlertCircle className="size-3.5" />
                        {p.tasks_overdue} late
                      </span>
                    )}
                    <span className="ml-auto flex items-center gap-2">
                      {p.budget > 0 && <span className="num">{money(p.budget, org.currency, { compact: true })}</span>}
                      <Avatar name={p.owner_name} size={20} />
                    </span>
                  </div>
                </div>
              </Link>
            );
          })}
        </div>
      )}
      <ProjectDrawer open={open} onClose={() => setOpen(false)} onSaved={(p) => router.push(href(`/projects/${p.id}`))} />
    </>
  );
}

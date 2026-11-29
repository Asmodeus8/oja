"use client";

import { Pencil } from "lucide-react";
import Link from "next/link";
import { use, useState } from "react";
import { ProjectDrawer, projectTone } from "@/components/project-forms";
import { useOrg } from "@/components/shell";
import { TaskBoard } from "@/components/task-board";
import { Avatar, Badge, Button, Card, CardHeader, PageHeader, Progress, Skeleton, Stat, Table, Tabs } from "@/components/ui";
import { useQuery, type List } from "@/lib/api";
import { date, label, minutes, money } from "@/lib/format";
import type { Project, Task, TimeEntry } from "@/lib/types";

export default function ProjectPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const { path, href, org } = useOrg();
  const p = useQuery<Project>(path(`/projects/${id}`));
  const tasks = useQuery<List<Task>>(path(`/projects/tasks?project_id=${id}`));
  const time = useQuery<List<TimeEntry>>(path(`/projects/time?project_id=${id}&limit=100`));
  const [tab, setTab] = useState<"board" | "time">("board");
  const [edit, setEdit] = useState(false);
  if (!p.data) return <Skeleton className="h-60" />;
  const d = p.data;
  const progress = d.tasks_total ? d.tasks_done / d.tasks_total : 0;
  const billable = time.data?.items.filter((e) => e.billable).reduce((s, e) => s + e.minutes, 0) ?? 0;

  return (
    <>
      <PageHeader
        back={{ href: href("/projects"), label: "Projects" }}
        title={
          <span className="flex items-center gap-3">
            {d.name}
            <Badge tone={projectTone[d.status]}>{label(d.status)}</Badge>
          </span>
        }
        sub={
          d.company_id ? (
            <Link href={href(`/crm/companies/${d.company_id}`)} className="hover:text-brand">
              {d.company_name}
            </Link>
          ) : (
            "Internal project"
          )
        }
        actions={
          <Button icon={<Pencil className="size-3.5" />} onClick={() => setEdit(true)}>
            Edit
          </Button>
        }
      />
      <div className="mb-4 grid grid-cols-2 gap-3 lg:grid-cols-4">
        <Card>
          <div className="text-[12px] font-medium text-muted">Progress</div>
          <div className="num mt-1 text-[22px] font-semibold">{Math.round(progress * 100)}%</div>
          <div className="mt-2">
            <Progress value={progress} tone={d.status === "completed" ? "good" : "brand"} />
          </div>
        </Card>
        <Stat label="Due" value={d.due_date ? date(d.due_date, true) : "—"} sub={d.start_date ? `Started ${date(d.start_date, true)}` : undefined} tone={d.tasks_overdue ? "bad" : undefined} />
        <Stat label="Time logged" value={minutes(d.minutes_logged)} sub={`${minutes(billable)} billable`} />
        <Stat label="Budget" value={d.budget ? money(d.budget, org.currency, { compact: true }) : "—"} sub={<span className="inline-flex items-center gap-1.5"><Avatar name={d.owner_name} size={16} /> {d.owner_name}</span>} />
      </div>
      {d.description && <p className="mb-4 max-w-3xl text-[13.5px] text-ink-2">{d.description}</p>}
      <div className="mb-3">
        <Tabs value={tab} onChange={setTab} items={[{ value: "board", label: "Board", count: d.tasks_total }, { value: "time", label: "Time log", count: time.data?.total }]} />
      </div>
      {tab === "board" ? (
        tasks.data ? <TaskBoard tasks={tasks.data.items} projectId={id} /> : <Skeleton className="h-80" />
      ) : (
        <Card pad={false}>
          <CardHeader title="Time log" sub={`${minutes(d.minutes_logged)} total`} />
          <Table
            rows={time.data?.items}
            loading={time.loading}
            rowKey={(e) => e.id}
            columns={[
              { key: "d", header: "Date", cell: (e) => <span className="num text-muted">{date(e.date, true)}</span> },
              { key: "w", header: "Who", cell: (e) => e.user_name },
              { key: "t", header: "Task", hide: "md", cell: (e) => e.task_title ?? <span className="text-faint">—</span> },
              { key: "n", header: "Note", hide: "lg", cell: (e) => <span className="text-ink-2">{e.note || "—"}</span> },
              { key: "b", header: "Billable", hide: "sm", cell: (e) => (e.billable ? <Badge tone="good">Yes</Badge> : <Badge>No</Badge>) },
              { key: "m", header: "Time", align: "right", cell: (e) => <span className="num font-medium">{minutes(e.minutes)}</span> },
            ]}
          />
        </Card>
      )}
      <ProjectDrawer open={edit} onClose={() => setEdit(false)} project={d} />
    </>
  );
}

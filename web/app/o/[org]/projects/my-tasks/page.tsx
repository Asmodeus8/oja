"use client";

import { useOrg } from "@/components/shell";
import { TaskBoard } from "@/components/task-board";
import { PageHeader, Skeleton } from "@/components/ui";
import { useQuery, type List } from "@/lib/api";
import type { Task } from "@/lib/types";

export default function MyTasks() {
  const { path } = useOrg();
  const tasks = useQuery<List<Task>>(path("/projects/tasks?mine=true"));
  const open = tasks.data?.items.filter((t) => t.status !== "done").length;
  return (
    <>
      <PageHeader title="My tasks" sub={open !== undefined ? `${open} open across all projects` : undefined} />
      {tasks.data ? <TaskBoard tasks={tasks.data.items} showProject /> : <Skeleton className="h-80" />}
    </>
  );
}

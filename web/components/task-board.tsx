"use client";

import { CalendarDays, Clock, MessageSquare, Plus } from "lucide-react";
import { useMemo, useState } from "react";
import { api, invalidate } from "@/lib/api";
import { date, minutes } from "@/lib/format";
import type { Task, TaskStatus } from "@/lib/types";
import { TaskDrawer, priorityTone, statusLabel } from "./project-forms";
import { useOrg } from "./shell";
import { Avatar, Badge, cx } from "./ui";

const columns: TaskStatus[] = ["todo", "in_progress", "review", "done"];
const dot: Record<TaskStatus, string> = { todo: "bg-faint", in_progress: "bg-info", review: "bg-plum", done: "bg-good" };

export function TaskBoard({ tasks, projectId, showProject }: { tasks: Task[]; projectId?: string; showProject?: boolean }) {
  const { path, toast } = useOrg();
  const [local, setLocal] = useState<Record<string, TaskStatus>>({});
  const [drag, setDrag] = useState<string | null>(null);
  const [over, setOver] = useState<TaskStatus | null>(null);
  const [drawer, setDrawer] = useState<{ open: boolean; task?: Task | null; status?: TaskStatus }>({ open: false });
  const all = useMemo(() => tasks.map((t) => (local[t.id] ? { ...t, status: local[t.id] } : t)), [tasks, local]);

  async function drop(status: TaskStatus) {
    const id = drag;
    setDrag(null);
    setOver(null);
    const t = all.find((x) => x.id === id);
    if (!t || t.status === status) return;
    setLocal((l) => ({ ...l, [t.id]: status }));
    try {
      await api(path(`/projects/tasks/${t.id}`), { method: "PATCH", body: { status } });
      invalidate(path("/projects"));
      if (status === "done") toast(`Done: ${t.title}`);
    } catch (e) {
      setLocal((l) => {
        const n = { ...l };
        delete n[t.id];
        return n;
      });
      toast((e as Error).message, "bad");
    }
  }

  const today = new Date();
  today.setHours(0, 0, 0, 0);

  return (
    <>
      <div className="-mx-4 overflow-x-auto px-4 pb-2 sm:mx-0 sm:px-0">
        <div className="grid min-w-[880px] grid-cols-4 gap-3">
          {columns.map((c) => {
            const items = all.filter((t) => t.status === c);
            return (
              <div
                key={c}
                onDragOver={(e) => {
                  e.preventDefault();
                  setOver(c);
                }}
                onDragLeave={(e) => !e.currentTarget.contains(e.relatedTarget as Node) && setOver(null)}
                onDrop={() => drop(c)}
                className={cx("flex flex-col rounded-lg border p-2 transition-colors", over === c ? "border-brand/40 bg-brand-soft/60" : "border-transparent bg-sunken/70")}
              >
                <div className="flex items-center gap-2 px-1.5 pt-1 pb-2.5">
                  <span className={cx("size-2 rounded-full", dot[c])} />
                  <span className="text-[13px] font-semibold">{statusLabel[c]}</span>
                  <span className="num text-[12px] text-muted">{items.length}</span>
                  {projectId && (
                    <button onClick={() => setDrawer({ open: true, task: null, status: c })} className="ml-auto rounded p-0.5 text-faint hover:bg-surface hover:text-ink" aria-label={`Add to ${statusLabel[c]}`}>
                      <Plus className="size-3.5" />
                    </button>
                  )}
                </div>
                <div className="flex min-h-20 flex-col gap-2">
                  {items.map((t) => {
                    const late = t.status !== "done" && t.due_date && new Date(`${t.due_date}T00:00:00`) < today;
                    return (
                      <button
                        key={t.id}
                        draggable
                        onDragStart={() => setDrag(t.id)}
                        onDragEnd={() => {
                          setDrag(null);
                          setOver(null);
                        }}
                        onClick={() => setDrawer({ open: true, task: t })}
                        className={cx(
                          "rounded-md border border-line bg-surface p-2.5 text-left shadow-[0_1px_1px_rgb(0_0_0/0.03)] transition hover:border-line-strong",
                          drag === t.id && "opacity-40",
                        )}
                      >
                        {showProject && <div className="mb-0.5 truncate text-[11.5px] font-medium text-brand">{t.project_name}</div>}
                        <div className={cx("text-[13px] leading-snug", t.status === "done" && "text-muted line-through decoration-faint")}>{t.title}</div>
                        <div className="mt-2 flex items-center gap-2 text-[11.5px] text-muted">
                          {t.priority !== "medium" && <Badge tone={priorityTone[t.priority]}>{t.priority}</Badge>}
                          {t.due_date && (
                            <span className={cx("inline-flex items-center gap-1", late && "font-medium text-bad")}>
                              <CalendarDays className="size-3" />
                              {date(t.due_date, true)}
                            </span>
                          )}
                          {t.minutes_logged > 0 && (
                            <span className="inline-flex items-center gap-1">
                              <Clock className="size-3" />
                              {minutes(t.minutes_logged)}
                            </span>
                          )}
                          {t.comments > 0 && (
                            <span className="inline-flex items-center gap-1">
                              <MessageSquare className="size-3" />
                              {t.comments}
                            </span>
                          )}
                          <span className="ml-auto">
                            <Avatar name={t.assignee_name} size={18} />
                          </span>
                        </div>
                      </button>
                    );
                  })}
                </div>
              </div>
            );
          })}
        </div>
      </div>
      <TaskDrawer open={drawer.open} task={drawer.task} projectId={projectId} status={drawer.status} onClose={() => setDrawer({ open: false })} />
    </>
  );
}

"use client";

import { Clock, MessageSquare, Trash2 } from "lucide-react";
import { useState } from "react";
import { api, invalidate, useMutation, useQuery, type List } from "@/lib/api";
import { date, label, minutes, relative, today } from "@/lib/format";
import type { Comment, Priority, Project, Task, TaskStatus, TimeEntry } from "@/lib/types";
import { MoneyInput } from "./money-input";
import { CompanyPicker, DealPicker } from "./pickers";
import { MemberSelect, useOrg } from "./shell";
import { whenOpen, Avatar, Button, Drawer, ErrorNote, Field, Input, Select, Textarea, type Tone } from "./ui";

export const statusLabel: Record<TaskStatus, string> = { todo: "To do", in_progress: "In progress", review: "In review", done: "Done" };
export const priorityTone: Record<Priority, Tone> = { low: "neutral", medium: "info", high: "warn", urgent: "bad" };
export const projectTone: Record<Project["status"], Tone> = { active: "brand", on_hold: "warn", completed: "good", archived: "neutral" };

function ProjectDrawerBody({ open, onClose, project, onSaved }: { open: boolean; onClose: () => void; project?: Project | null; onSaved?: (p: Project) => void }) {
  const { path, org, toast, me } = useOrg();
  function init() {
    return {
      name: project?.name ?? "",
      description: project?.description ?? "",
      status: project?.status ?? "active",
      company_id: project?.company_id ?? null,
      deal_id: project?.deal_id ?? null,
      owner_id: project?.owner_id ?? me.user.id,
      start_date: project?.start_date ?? today(),
      due_date: project?.due_date ?? "",
      budget: project?.budget ?? 0,
    };
  }
  const [form, setForm] = useState(() => init());
  const save = useMutation(async () => {
    const body = { ...form, due_date: form.due_date || null, start_date: form.start_date || null };
    const p = project
      ? await api<Project>(path(`/projects/${project.id}`), { method: "PATCH", body })
      : await api<Project>(path("/projects/"), { body });
    invalidate(path("/projects"));
    toast(project ? "Project updated" : "Project created");
    onSaved?.(p);
    onClose();
  });
  const f = save.error?.fields ?? {};
  return (
    <Drawer
      open={open}
      onClose={onClose}
      title={project ? "Edit project" : "New project"}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" onClick={() => save.run()} busy={save.busy}>
            {project ? "Save" : "Create project"}
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        {save.error && !Object.keys(f).length && <ErrorNote error={save.error} />}
        <Field label="Name" error={f.name}>
          <Input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} autoFocus invalid={!!f.name} />
        </Field>
        <Field label="Description">
          <Textarea value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} className="min-h-16" />
        </Field>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Status">
            <Select value={form.status} onChange={(e) => setForm({ ...form, status: e.target.value as Project["status"] })}>
              {(["active", "on_hold", "completed", "archived"] as const).map((s) => (
                <option key={s} value={s}>
                  {label(s)}
                </option>
              ))}
            </Select>
          </Field>
          <Field label="Lead">
            <MemberSelect value={form.owner_id} onChange={(v) => setForm({ ...form, owner_id: v ?? "" })} />
          </Field>
        </div>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Start">
            <Input type="date" value={form.start_date ?? ""} onChange={(e) => setForm({ ...form, start_date: e.target.value })} />
          </Field>
          <Field label="Due" error={f.due_date}>
            <Input type="date" value={form.due_date ?? ""} onChange={(e) => setForm({ ...form, due_date: e.target.value })} invalid={!!f.due_date} />
          </Field>
        </div>
        <Field label="Customer">
          <CompanyPicker value={form.company_id} onChange={(v) => setForm({ ...form, company_id: v, deal_id: null })} placeholder="Internal project" />
        </Field>
        <Field label="Deal">
          <DealPicker value={form.deal_id} onChange={(v) => setForm({ ...form, deal_id: v })} companyId={form.company_id} />
        </Field>
        <Field label="Budget">
          <MoneyInput value={form.budget} onChange={(v) => setForm({ ...form, budget: v })} currency={org.currency} />
        </Field>
      </div>
    </Drawer>
  );
}

function TaskDrawerBody({ open, onClose, task, projectId, status }: { open: boolean; onClose: () => void; task?: Task | null; projectId?: string; status?: TaskStatus }) {
  const { path, toast } = useOrg();
  function init() {
    return {
      title: task?.title ?? "",
      description: task?.description ?? "",
      status: task?.status ?? status ?? ("todo" as TaskStatus),
      priority: task?.priority ?? ("medium" as Priority),
      assignee_id: task?.assignee_id ?? null,
      due_date: task?.due_date ?? "",
    };
  }
  const [form, setForm] = useState(() => init());
  const save = useMutation(async () => {
    const body = { ...form, due_date: form.due_date || null };
    if (task) await api(path(`/projects/tasks/${task.id}`), { method: "PATCH", body });
    else await api(path("/projects/tasks"), { body: { ...body, project_id: projectId } });
    invalidate(path("/projects"));
    toast(task ? "Task updated" : "Task added");
    onClose();
  });
  const remove = useMutation(async () => {
    if (!task || !confirm(`Delete "${task.title}"?`)) return;
    await api(path(`/projects/tasks/${task.id}`), { method: "DELETE" });
    invalidate(path("/projects"));
    toast("Task deleted");
    onClose();
  });
  const f = save.error?.fields ?? {};
  return (
    <Drawer
      open={open}
      onClose={onClose}
      width={560}
      title={task ? task.title : "New task"}
      sub={task?.project_name}
      footer={
        <>
          {task && (
            <Button variant="ghost" className="mr-auto text-bad" icon={<Trash2 className="size-3.5" />} onClick={() => remove.run()}>
              Delete
            </Button>
          )}
          <Button onClick={onClose}>Close</Button>
          <Button variant="primary" onClick={() => save.run()} busy={save.busy}>
            {task ? "Save" : "Add task"}
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        {save.error && !Object.keys(f).length && <ErrorNote error={save.error} />}
        <Field label="Title" error={f.title}>
          <Input value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} autoFocus={!task} invalid={!!f.title} />
        </Field>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Status">
            <Select value={form.status} onChange={(e) => setForm({ ...form, status: e.target.value as TaskStatus })}>
              {(Object.keys(statusLabel) as TaskStatus[]).map((s) => (
                <option key={s} value={s}>
                  {statusLabel[s]}
                </option>
              ))}
            </Select>
          </Field>
          <Field label="Priority">
            <Select value={form.priority} onChange={(e) => setForm({ ...form, priority: e.target.value as Priority })}>
              {(["low", "medium", "high", "urgent"] as const).map((p) => (
                <option key={p} value={p}>
                  {label(p)}
                </option>
              ))}
            </Select>
          </Field>
          <Field label="Assignee">
            <MemberSelect value={form.assignee_id} onChange={(v) => setForm({ ...form, assignee_id: v })} />
          </Field>
          <Field label="Due">
            <Input type="date" value={form.due_date ?? ""} onChange={(e) => setForm({ ...form, due_date: e.target.value })} />
          </Field>
        </div>
        <Field label="Details">
          <Textarea value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
        </Field>
        {task && <TaskExtras task={task} />}
      </div>
    </Drawer>
  );
}

function TaskExtras({ task }: { task: Task }) {
  const { path, toast } = useOrg();
  const comments = useQuery<List<Comment>>(path(`/projects/tasks/${task.id}/comments`));
  const time = useQuery<List<TimeEntry>>(path(`/projects/time?task_id=${task.id}`));
  const [body, setBody] = useState("");
  const [mins, setMins] = useState("60");
  const [note, setNote] = useState("");
  const post = useMutation(async () => {
    await api(path(`/projects/tasks/${task.id}/comments`), { body: { body } });
    setBody("");
    invalidate(path("/projects"));
  });
  const log = useMutation(async () => {
    await api(path("/projects/time"), { body: { project_id: task.project_id, task_id: task.id, minutes: Number(mins), note, date: today() } });
    setNote("");
    invalidate(path("/projects"));
    toast(`Logged ${minutes(Number(mins))}`);
  });
  const total = time.data?.items.reduce((s, e) => s + e.minutes, 0) ?? 0;
  return (
    <>
      <div className="border-t border-line pt-4">
        <div className="mb-2 flex items-center gap-2 text-[13px] font-semibold">
          <Clock className="size-3.5 text-muted" /> Time <span className="num font-normal text-muted">{minutes(total)} logged</span>
        </div>
        <div className="flex gap-2">
          <Select value={mins} onChange={(e) => setMins(e.target.value)} className="w-28">
            {[15, 30, 45, 60, 90, 120, 180, 240, 480].map((m) => (
              <option key={m} value={m}>
                {minutes(m)}
              </option>
            ))}
          </Select>
          <Input value={note} onChange={(e) => setNote(e.target.value)} placeholder="What did you do?" />
          <Button onClick={() => log.run()} busy={log.busy}>
            Log
          </Button>
        </div>
        <ErrorNote error={log.error} />
        {time.data && time.data.items.length > 0 && (
          <ul className="mt-2 space-y-1 text-[12.5px] text-ink-2">
            {time.data.items.slice(0, 5).map((e) => (
              <li key={e.id} className="flex gap-2">
                <span className="num w-14 text-muted">{minutes(e.minutes)}</span>
                <span className="flex-1 truncate">{e.note || "—"}</span>
                <span className="text-muted">
                  {e.user_name} · {date(e.date, true)}
                </span>
              </li>
            ))}
          </ul>
        )}
      </div>
      <div className="border-t border-line pt-4">
        <div className="mb-2 flex items-center gap-2 text-[13px] font-semibold">
          <MessageSquare className="size-3.5 text-muted" /> Comments
        </div>
        <ul className="space-y-3">
          {comments.data?.items.map((c) => (
            <li key={c.id} className="flex gap-2.5">
              <Avatar name={c.user_name} size={24} />
              <div className="min-w-0 flex-1 rounded-lg bg-sunken px-3 py-2">
                <div className="text-[12px] text-muted">
                  <span className="font-medium text-ink">{c.user_name}</span> · {relative(c.created_at)}
                </div>
                <p className="text-[13px] whitespace-pre-line">{c.body}</p>
              </div>
            </li>
          ))}
        </ul>
        <div className="mt-3 flex gap-2">
          <Input
            value={body}
            onChange={(e) => setBody(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && body.trim() && post.run()}
            placeholder="Write a comment"
          />
          <Button onClick={() => post.run()} disabled={!body.trim()} busy={post.busy}>
            Post
          </Button>
        </div>
      </div>
    </>
  );
}

export const ProjectDrawer = whenOpen(ProjectDrawerBody);

export const TaskDrawer = whenOpen(TaskDrawerBody);

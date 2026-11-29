"use client";

import { Check, Plus } from "lucide-react";
import { useState } from "react";
import { api, invalidate, useQuery, type List } from "@/lib/api";
import { dateTime, relative } from "@/lib/format";
import type { Activity } from "@/lib/types";
import { ActivityDrawer, activityIcons } from "./crm-forms";
import { useOrg } from "./shell";
import { Avatar, Button, Card, CardHeader, Empty, Skeleton, cx } from "./ui";

export function ActivityTimeline({ filter, defaults, title = "Activity" }: { filter: string; defaults: Parameters<typeof ActivityDrawer>[0]["defaults"]; title?: string }) {
  const { path, toast } = useOrg();
  const q = useQuery<List<Activity>>(path(`/crm/activities?${filter}&limit=100`));
  const [edit, setEdit] = useState<{ open: boolean; a?: Activity | null }>({ open: false });

  async function toggle(a: Activity) {
    await api(path(`/crm/activities/${a.id}`), { method: "PATCH", body: { done: !a.done_at } });
    invalidate(path("/crm"));
    toast(a.done_at ? "Reopened" : "Marked done");
  }

  return (
    <Card pad={false}>
      <CardHeader
        title={title}
        action={
          <Button size="sm" icon={<Plus className="size-3.5" />} onClick={() => setEdit({ open: true, a: null })}>
            Log
          </Button>
        }
      />
      {!q.data ? (
        <div className="space-y-3 p-4">
          <Skeleton className="h-10" />
          <Skeleton className="h-10" />
        </div>
      ) : q.data.items.length === 0 ? (
        <Empty title="No activity yet">Log calls, meetings and notes to keep the whole team in the loop.</Empty>
      ) : (
        <ol className="relative px-4 py-3">
          {q.data.items.map((a, i) => {
            const Icon = activityIcons[a.kind];
            const late = !a.done_at && a.due_at && new Date(a.due_at) < new Date();
            return (
              <li key={a.id} className="relative flex gap-3 pb-4 last:pb-1">
                {i < q.data!.items.length - 1 && <span className="absolute top-8 bottom-0 left-[13px] w-px bg-line" />}
                <span
                  className={cx(
                    "relative z-10 grid size-7 shrink-0 place-items-center rounded-full border",
                    a.done_at ? "border-line bg-sunken text-muted" : late ? "border-bad/30 bg-bad-soft text-bad" : "border-brand/25 bg-brand-soft text-brand",
                  )}
                >
                  <Icon className="size-3.5" />
                </span>
                <div className="min-w-0 flex-1 pt-0.5">
                  <div className="flex items-start gap-2">
                    <button onClick={() => setEdit({ open: true, a })} className={cx("min-w-0 flex-1 text-left text-[13.5px] hover:text-brand", a.done_at && a.kind !== "note" && "text-muted line-through decoration-faint")}>
                      {a.subject}
                    </button>
                    {a.kind !== "note" && (
                      <button
                        onClick={() => toggle(a)}
                        className={cx(
                          "grid size-5 shrink-0 place-items-center rounded-full border transition-colors",
                          a.done_at ? "border-good bg-good text-white" : "border-line-strong text-transparent hover:border-good hover:text-good",
                        )}
                        aria-label={a.done_at ? "Reopen" : "Mark done"}
                      >
                        <Check className="size-3" strokeWidth={3} />
                      </button>
                    )}
                  </div>
                  {a.body && <p className="mt-0.5 text-[12.5px] whitespace-pre-line text-ink-2">{a.body}</p>}
                  <div className="mt-1 flex items-center gap-1.5 text-[12px] text-muted">
                    <Avatar name={a.owner_name} size={16} />
                    <span>{a.owner_name}</span>
                    <span>·</span>
                    <span className={cx(late && "font-medium text-bad")} title={dateTime(a.due_at ?? a.created_at)}>
                      {a.kind === "note" ? relative(a.created_at) : a.done_at ? `Done ${relative(a.done_at)}` : `Due ${relative(a.due_at)}`}
                    </span>
                  </div>
                </div>
              </li>
            );
          })}
        </ol>
      )}
      <ActivityDrawer open={edit.open} activity={edit.a} onClose={() => setEdit({ open: false })} defaults={defaults} />
    </Card>
  );
}

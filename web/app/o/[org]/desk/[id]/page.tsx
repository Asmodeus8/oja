"use client";

import { Lock, Send } from "lucide-react";
import Link from "next/link";
import { use, useState } from "react";
import { PriorityBadge, SlaChip, ticketTone } from "@/components/desk-ui";
import { MemberSelect, useOrg } from "@/components/shell";
import { Avatar, Badge, Button, Card, ErrorNote, Field, KV, PageHeader, Select, Skeleton, Textarea, cx } from "@/components/ui";
import { api, invalidate, useMutation, useQuery } from "@/lib/api";
import { dateTime, label, relative } from "@/lib/format";
import type { Priority, Ticket } from "@/lib/types";

export default function TicketPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const { path, href, toast } = useOrg();
  const q = useQuery<Ticket>(path(`/desk/tickets/${id}`));
  const [mode, setMode] = useState<"reply" | "note">("reply");
  const [body, setBody] = useState("");
  const send = useMutation(async (status?: string) => {
    await api(path(`/desk/tickets/${id}/messages`), { body: { kind: mode, body, status } });
    setBody("");
    invalidate(path("/desk"));
    toast(mode === "note" ? "Note added" : status === "resolved" ? "Replied and resolved" : "Reply sent");
  });
  const patch = useMutation(async (body: Record<string, unknown>) => {
    await api(path(`/desk/tickets/${id}`), { method: "PATCH", body });
    invalidate(path("/desk"));
    toast("Ticket updated");
  });
  const t = q.data;
  if (!t) return <Skeleton className="h-96" />;

  return (
    <>
      <PageHeader
        back={{ href: href("/desk"), label: "Desk" }}
        title={t.subject}
        sub={
          <span className="num flex items-center gap-2">
            {t.number} · via {label(t.channel)} · opened {relative(t.created_at)}
          </span>
        }
        actions={
          <>
            <Badge tone={ticketTone[t.status]} dot>
              {label(t.status)}
            </Badge>
            <PriorityBadge p={t.priority} />
          </>
        }
      />
      <div className="grid gap-4 lg:grid-cols-[1fr_300px]">
        <div className="space-y-3">
          {t.thread?.map((m) => {
            const customer = m.kind === "customer";
            const note = m.kind === "note";
            const who = customer ? t.contact_name ?? t.company_name ?? "Customer" : m.user_name ?? "Team";
            return (
              <div key={m.id} className={cx("flex gap-3", !customer && "flex-row-reverse")}>
                <Avatar name={who} size={30} />
                <div
                  className={cx(
                    "max-w-[78%] rounded-xl border px-4 py-3",
                    customer ? "rounded-tl-sm border-line bg-surface" : note ? "rounded-tr-sm border-warn/25 bg-warn-soft" : "rounded-tr-sm border-brand/20 bg-brand-soft",
                  )}
                >
                  <div className="mb-1 flex items-center gap-2 text-[12px] text-muted">
                    <span className="font-medium text-ink">{who}</span>
                    {note && (
                      <span className="inline-flex items-center gap-1 text-warn">
                        <Lock className="size-3" /> Internal note
                      </span>
                    )}
                    <span title={dateTime(m.created_at)}>{relative(m.created_at)}</span>
                  </div>
                  <p className="text-[13.5px] whitespace-pre-line">{m.body}</p>
                </div>
              </div>
            );
          })}

          <Card pad={false} className={cx(mode === "note" && "border-warn/40")}>
            <div className="flex gap-1 border-b border-line px-2 pt-2">
              {(["reply", "note"] as const).map((k) => (
                <button
                  key={k}
                  onClick={() => setMode(k)}
                  className={cx(
                    "rounded-t-md px-3 py-1.5 text-[13px] font-medium",
                    mode === k ? (k === "note" ? "bg-warn-soft text-warn" : "bg-brand-soft text-brand-ink") : "text-muted hover:text-ink",
                  )}
                >
                  {k === "reply" ? "Reply to customer" : "Internal note"}
                </button>
              ))}
            </div>
            <div className="p-3">
              <Textarea
                value={body}
                onChange={(e) => setBody(e.target.value)}
                placeholder={mode === "reply" ? `Write to ${t.contact_name ?? "the customer"}…` : "Only your team sees this"}
                className={cx("min-h-28 border-0 px-1 focus:ring-0", mode === "note" && "bg-transparent")}
              />
              <ErrorNote error={send.error} />
              <div className="mt-2 flex items-center justify-end gap-2">
                {mode === "reply" && t.status !== "resolved" && (
                  <Button onClick={() => send.run("resolved")} disabled={!body.trim()} busy={send.busy}>
                    Send and resolve
                  </Button>
                )}
                <Button variant="primary" icon={<Send className="size-3.5" />} onClick={() => send.run()} disabled={!body.trim()} busy={send.busy}>
                  {mode === "reply" ? "Send reply" : "Add note"}
                </Button>
              </div>
            </div>
          </Card>
        </div>

        <div className="space-y-4">
          <Card>
            <div className="space-y-3">
              <Field label="Status">
                <Select value={t.status} onChange={(e) => patch.run({ status: e.target.value })}>
                  <option value="open">Open</option>
                  <option value="pending">Pending customer</option>
                  <option value="resolved">Resolved</option>
                  <option value="closed">Closed</option>
                </Select>
              </Field>
              <Field label="Priority" hint="Changing priority recalculates the SLA targets">
                <Select value={t.priority} onChange={(e) => patch.run({ priority: e.target.value as Priority })}>
                  <option value="low">Low</option>
                  <option value="medium">Medium</option>
                  <option value="high">High</option>
                  <option value="urgent">Urgent</option>
                </Select>
              </Field>
              <Field label="Assignee">
                <MemberSelect value={t.assignee_id} onChange={(v) => patch.run({ assignee_id: v ?? "" })} />
              </Field>
            </div>
          </Card>
          <Card>
            <div className="mb-3 text-[13px] font-semibold">SLA</div>
            <SlaChip t={t} />
            <dl className="mt-3 space-y-1.5 text-[12.5px]">
              <div className="flex justify-between">
                <dt className="text-muted">First reply due</dt>
                <dd className={cx(t.first_response_breached && "text-bad")}>{dateTime(t.first_response_due)}</dd>
              </div>
              <div className="flex justify-between">
                <dt className="text-muted">First replied</dt>
                <dd>{t.first_responded_at ? dateTime(t.first_responded_at) : "Not yet"}</dd>
              </div>
              <div className="flex justify-between">
                <dt className="text-muted">Resolve by</dt>
                <dd className={cx(t.resolution_breached && "text-bad")}>{dateTime(t.resolution_due)}</dd>
              </div>
            </dl>
          </Card>
          <Card>
            <KV
              items={[
                ["Company", t.company_id ? <Link href={href(`/crm/companies/${t.company_id}`)} className="text-brand hover:underline">{t.company_name}</Link> : null],
                ["Contact", t.contact_name],
                ["Email", t.contact_email && <a href={`mailto:${t.contact_email}`} className="text-brand hover:underline">{t.contact_email}</a>],
              ]}
            />
          </Card>
        </div>
      </div>
    </>
  );
}

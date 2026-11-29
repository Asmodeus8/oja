"use client";

import { LogIn, LogOut } from "lucide-react";
import { useState } from "react";
import { useOrg } from "@/components/shell";
import { Badge, Button, Card, ErrorNote, Input, PageHeader, Person, Stat, Table } from "@/components/ui";
import { api, invalidate, useMutation, useQuery, type List } from "@/lib/api";
import { minutes, time, today } from "@/lib/format";

type Row = { employee_id: string; employee_name: string; department: string; check_in: string | null; check_out: string | null; on_leave: boolean; minutes: number };
type MyDay = { linked: boolean; check_in?: string | null; check_out?: string | null };

export default function Attendance() {
  const { path, can, toast } = useOrg();
  const [day, setDay] = useState(today());
  const rows = useQuery<List<Row>>(can("admin") ? path(`/people/attendance?date=${day}`) : null);
  const mine = useQuery<MyDay>(path("/people/attendance/today"));
  const clock = useMutation(async (action: "in" | "out") => {
    await api(path(`/people/attendance/${action}`), { method: "POST" });
    invalidate(path("/people"));
    toast(action === "in" ? "Checked in. Have a good day" : "Checked out");
  });
  const r = rows.data?.items ?? [];
  const present = r.filter((x) => x.check_in).length;
  const leave = r.filter((x) => x.on_leave).length;
  const late = r.filter((x) => x.check_in && new Date(x.check_in).getHours() * 60 + new Date(x.check_in).getMinutes() > 8 * 60 + 30).length;
  const m = mine.data;

  return (
    <>
      <PageHeader title="Attendance" actions={can("admin") && <Input type="date" value={day} onChange={(e) => setDay(e.target.value)} className="w-40" aria-label="Day" />} />
      {m?.linked && (
        <Card className="mb-4 flex flex-wrap items-center gap-4">
          <div className="flex-1">
            <div className="text-[12px] font-medium text-muted">Your day</div>
            <div className="mt-0.5 text-[15px] font-medium">
              {m.check_in ? (m.check_out ? `Checked in ${time(m.check_in)}, out ${time(m.check_out)}` : `Checked in at ${time(m.check_in)}`) : "You haven't checked in yet"}
            </div>
          </div>
          <ErrorNote error={clock.error} />
          {!m.check_in && (
            <Button variant="primary" icon={<LogIn className="size-4" />} onClick={() => clock.run("in")} busy={clock.busy}>
              Check in
            </Button>
          )}
          {m.check_in && !m.check_out && (
            <Button icon={<LogOut className="size-4" />} onClick={() => clock.run("out")} busy={clock.busy}>
              Check out
            </Button>
          )}
        </Card>
      )}
      {can("admin") && (
        <>
          <div className="mb-4 grid grid-cols-2 gap-3 lg:grid-cols-4">
            <Stat label="Present" value={rows.data ? `${present}/${r.length - leave}` : "…"} />
            <Stat label="On leave" value={rows.data ? leave : "…"} />
            <Stat label="After 8:30" value={rows.data ? late : "…"} tone={late ? "warn" : undefined} />
            <Stat label="Not in" value={rows.data ? r.length - present - leave : "…"} />
          </div>
          <Card pad={false}>
            <Table
              loading={rows.loading}
              rows={rows.data?.items}
              rowKey={(x) => x.employee_id}
              columns={[
                { key: "n", header: "Person", cell: (x) => <Person name={x.employee_name} sub={x.department} /> },
                {
                  key: "s",
                  header: "Status",
                  cell: (x) =>
                    x.on_leave ? <Badge tone="warn">On leave</Badge> : x.check_out ? <Badge>Left</Badge> : x.check_in ? <Badge tone="good" dot>In</Badge> : <Badge tone="neutral">Not in</Badge>,
                },
                { key: "i", header: "Checked in", cell: (x) => <span className="num">{x.check_in ? time(x.check_in) : <span className="text-faint">—</span>}</span> },
                { key: "o", header: "Checked out", hide: "sm", cell: (x) => <span className="num">{x.check_out ? time(x.check_out) : <span className="text-faint">—</span>}</span> },
                { key: "h", header: "Hours", align: "right", cell: (x) => <span className="num">{x.minutes ? minutes(x.minutes) : "—"}</span> },
              ]}
            />
          </Card>
        </>
      )}
    </>
  );
}

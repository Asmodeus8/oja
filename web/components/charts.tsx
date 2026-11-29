"use client";

import { useEffect, useRef, useState } from "react";
import { money } from "@/lib/format";

export const SERIES = { income: "#14876b", expenses: "#b97a1f" };

const monthName = new Intl.DateTimeFormat("en-GB", { month: "short" });

export function IncomeExpenseChart({ months, currency }: { months: { month: string; income: number; expenses: number }[]; currency: string }) {
  const [hover, setHover] = useState<number | null>(null);
  const box = useRef<HTMLDivElement>(null);
  const [W, setW] = useState(640);
  useEffect(() => {
    if (!box.current) return;
    const ro = new ResizeObserver(([e]) => setW(Math.max(300, Math.round(e.contentRect.width))));
    ro.observe(box.current);
    return () => ro.disconnect();
  }, []);
  const H = 220;
  const pad = { l: 48, r: 8, t: 12, b: 26 };
  const max = Math.max(1, ...months.flatMap((m) => [m.income, m.expenses]));
  const step = niceStep(max / 4);
  const top = Math.ceil(max / step) * step;
  const ticks = Array.from({ length: Math.round(top / step) + 1 }, (_, i) => i * step);
  const plotW = W - pad.l - pad.r;
  const plotH = H - pad.t - pad.b;
  const band = plotW / months.length;
  const barW = Math.min(22, (band - 18) / 2);
  const y = (v: number) => pad.t + plotH - (v / top) * plotH;

  return (
    <div className="relative" ref={box}>
      <div className="mb-3 flex items-center gap-4 text-[12px] text-ink-2">
        <span className="inline-flex items-center gap-1.5">
          <span className="size-2.5 rounded-sm" style={{ background: SERIES.income }} />
          Income
        </span>
        <span className="inline-flex items-center gap-1.5">
          <span className="size-2.5 rounded-sm" style={{ background: SERIES.expenses }} />
          Expenses
        </span>
      </div>
      <svg viewBox={`0 0 ${W} ${H}`} width={W} height={H} className="block max-w-full" role="img" aria-label="Income and expenses by month">
        {ticks.map((t) => (
          <g key={t}>
            <line x1={pad.l} x2={W - pad.r} y1={y(t)} y2={y(t)} stroke="#ebe9e3" strokeWidth={1} />
            <text x={pad.l - 8} y={y(t) + 3.5} textAnchor="end" className="num fill-[#a3a097] text-[10.5px]">
              {money(t, currency, { compact: true })}
            </text>
          </g>
        ))}
        {months.map((m, i) => {
          const cx = pad.l + band * i + band / 2;
          const d = new Date(`${m.month}-01T00:00:00`);
          return (
            <g key={m.month} onMouseEnter={() => setHover(i)} onMouseLeave={() => setHover(null)}>
              <rect x={pad.l + band * i} y={pad.t} width={band} height={plotH} fill={hover === i ? "#f4f3ef" : "transparent"} />
              <Bar x={cx - barW - 1} y={y(m.income)} w={barW} h={pad.t + plotH - y(m.income)} fill={SERIES.income} />
              <Bar x={cx + 1} y={y(m.expenses)} w={barW} h={pad.t + plotH - y(m.expenses)} fill={SERIES.expenses} />
              <text x={cx} y={H - 8} textAnchor="middle" className="fill-[#77746b] text-[11px]">
                {monthName.format(d)}
              </text>
            </g>
          );
        })}
        <line x1={pad.l} x2={W - pad.r} y1={pad.t + plotH} y2={pad.t + plotH} stroke="#d3d0c6" />
      </svg>
      {hover !== null && months[hover] && (
        <div
          className="animate-fade pointer-events-none absolute top-8 z-10 min-w-40 rounded-lg border border-line bg-surface px-3 py-2 text-[12px] shadow-pop"
          style={{ left: `clamp(0px, calc(${((pad.l + band * hover + band / 2) / W) * 100}% - 80px), calc(100% - 170px))` }}
        >
          <div className="mb-1 font-medium text-ink">
            {new Intl.DateTimeFormat("en-GB", { month: "long", year: "numeric" }).format(new Date(`${months[hover].month}-01T00:00:00`))}
          </div>
          <Row color={SERIES.income} label="Income" value={money(months[hover].income, currency)} />
          <Row color={SERIES.expenses} label="Expenses" value={money(months[hover].expenses, currency)} />
          <div className="mt-1 flex justify-between border-t border-line pt-1 text-ink">
            <span>Net</span>
            <span className="num font-medium">{money(months[hover].income - months[hover].expenses, currency, { sign: true })}</span>
          </div>
        </div>
      )}
      <table className="sr-only">
        <caption>Income and expenses by month</caption>
        <thead>
          <tr>
            <th>Month</th>
            <th>Income</th>
            <th>Expenses</th>
          </tr>
        </thead>
        <tbody>
          {months.map((m) => (
            <tr key={m.month}>
              <td>{m.month}</td>
              <td>{money(m.income, currency)}</td>
              <td>{money(m.expenses, currency)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function Row({ color, label, value }: { color: string; label: string; value: string }) {
  return (
    <div className="flex items-center justify-between gap-4 text-ink-2">
      <span className="inline-flex items-center gap-1.5">
        <span className="size-2 rounded-sm" style={{ background: color }} />
        {label}
      </span>
      <span className="num text-ink">{value}</span>
    </div>
  );
}

function Bar({ x, y, w, h, fill }: { x: number; y: number; w: number; h: number; fill: string }) {
  if (h <= 0) return null;
  const r = Math.min(4, w / 2, h);
  return <path d={`M${x},${y + h} V${y + r} Q${x},${y} ${x + r},${y} H${x + w - r} Q${x + w},${y} ${x + w},${y + r} V${y + h} Z`} fill={fill} />;
}

function niceStep(raw: number) {
  const p = Math.pow(10, Math.floor(Math.log10(Math.max(raw, 1))));
  const n = raw / p;
  return (n <= 1 ? 1 : n <= 2 ? 2 : n <= 2.5 ? 2.5 : n <= 5 ? 5 : 10) * p;
}

export function StageBar({ stages, currency }: { stages: { name: string; kind: string; count: number; value: number }[]; currency: string }) {
  const open = stages.filter((s) => s.kind === "open");
  const max = Math.max(1, ...open.map((s) => s.value));
  return (
    <div className="space-y-2.5">
      {open.map((s) => (
        <div key={s.name} className="grid grid-cols-[110px_1fr_auto] items-center gap-3 text-[12.5px]">
          <span className="truncate text-ink-2">{s.name}</span>
          <div className="h-2 overflow-hidden rounded-full bg-sunken">
            <div className="h-full rounded-full bg-brand" style={{ width: `${(s.value / max) * 100}%` }} />
          </div>
          <span className="num w-24 text-right text-ink">
            {money(s.value, currency, { compact: true })} <span className="text-faint">· {s.count}</span>
          </span>
        </div>
      ))}
    </div>
  );
}

"use client";

import { X, Loader2, Search, ChevronDown, ChevronLeft, ChevronRight } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { createContext, useContext, useEffect, useId, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { initials } from "@/lib/format";

export function cx(...c: (string | false | null | undefined)[]) {
  return c.filter(Boolean).join(" ");
}

type ButtonProps = React.ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "primary" | "secondary" | "ghost" | "danger";
  size?: "sm" | "md";
  busy?: boolean;
  icon?: ReactNode;
};

const buttonBase =
  "inline-flex items-center justify-center gap-1.5 rounded-md font-medium whitespace-nowrap transition-colors disabled:opacity-50 disabled:pointer-events-none select-none";
const buttonVariants = {
  primary: "bg-brand text-white hover:bg-brand-hover shadow-[inset_0_-1px_0_rgb(0_0_0/0.15)]",
  secondary: "bg-surface text-ink border border-line-strong hover:bg-sunken",
  ghost: "text-ink-2 hover:bg-sunken hover:text-ink",
  danger: "bg-surface text-bad border border-line-strong hover:bg-bad-soft hover:border-bad/30",
};
const buttonSizes = { sm: "h-7 px-2.5 text-[13px]", md: "h-8.5 px-3.5 text-[13.5px]" };

export function Button({ variant = "secondary", size = "md", busy, icon, className, children, disabled, ...rest }: ButtonProps) {
  return (
    <button className={cx(buttonBase, buttonVariants[variant], buttonSizes[size], className)} disabled={disabled || busy} {...rest}>
      {busy ? <Loader2 className="size-3.5 animate-spin" /> : icon}
      {children}
    </button>
  );
}

export function LinkButton({
  href,
  variant = "secondary",
  size = "md",
  icon,
  children,
  className,
}: {
  href: string;
  variant?: ButtonProps["variant"];
  size?: ButtonProps["size"];
  icon?: ReactNode;
  children: ReactNode;
  className?: string;
}) {
  return (
    <Link href={href} className={cx(buttonBase, buttonVariants[variant], buttonSizes[size], className)}>
      {icon}
      {children}
    </Link>
  );
}

const inputBase =
  "w-full rounded-md border border-line-strong bg-surface px-2.5 text-[13.5px] text-ink placeholder:text-faint transition-colors hover:border-faint focus:border-brand focus:outline-none focus:ring-2 focus:ring-brand/15 disabled:bg-sunken disabled:text-muted";

export function Input({ className, invalid, ...rest }: React.InputHTMLAttributes<HTMLInputElement> & { invalid?: boolean }) {
  return <input className={cx(inputBase, "h-8.5", invalid && "border-bad focus:border-bad focus:ring-bad/15", className)} {...rest} />;
}

export function Textarea({ className, invalid, ...rest }: React.TextareaHTMLAttributes<HTMLTextAreaElement> & { invalid?: boolean }) {
  return <textarea className={cx(inputBase, "py-2 min-h-20 resize-y", invalid && "border-bad", className)} {...rest} />;
}

export function Select({ className, invalid, children, ...rest }: React.SelectHTMLAttributes<HTMLSelectElement> & { invalid?: boolean }) {
  return (
    <div className={cx("relative", className)}>
      <select className={cx(inputBase, "h-8.5 appearance-none pr-8", invalid && "border-bad")} {...rest}>
        {children}
      </select>
      <ChevronDown className="pointer-events-none absolute top-1/2 right-2.5 size-3.5 -translate-y-1/2 text-muted" />
    </div>
  );
}

const FieldCtx = createContext<string | undefined>(undefined);
export const useFieldId = () => useContext(FieldCtx);

export function Field({ label, error, hint, children, className }: { label: string; error?: string; hint?: string; children: ReactNode; className?: string }) {
  const id = useId();
  return (
    <FieldCtx.Provider value={id}>
      <label className={cx("flex flex-col gap-1.5", className)}>
        <span className="text-[12.5px] font-medium text-ink-2">{label}</span>
        {children}
        {error ? <span className="text-[12px] text-bad">{error}</span> : hint ? <span className="text-[12px] text-muted">{hint}</span> : null}
      </label>
    </FieldCtx.Provider>
  );
}

export function SearchInput({ value, onChange, placeholder = "Search", className }: { value: string; onChange: (v: string) => void; placeholder?: string; className?: string }) {
  return (
    <div className={cx("relative", className)}>
      <Search className="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-faint" />
      <Input value={value} onChange={(e) => onChange(e.target.value)} placeholder={placeholder} className="pl-8" />
    </div>
  );
}

const tones = {
  neutral: "bg-sunken text-ink-2 ring-line-strong/70",
  brand: "bg-brand-soft text-brand-ink ring-brand/20",
  good: "bg-good-soft text-good ring-good/20",
  warn: "bg-warn-soft text-warn ring-warn/20",
  bad: "bg-bad-soft text-bad ring-bad/20",
  info: "bg-info-soft text-info ring-info/20",
  plum: "bg-plum-soft text-plum ring-plum/20",
};
export type Tone = keyof typeof tones;

export function Badge({ tone = "neutral", children, dot, className }: { tone?: Tone; children: ReactNode; dot?: boolean; className?: string }) {
  return (
    <span className={cx("inline-flex h-5.5 items-center gap-1.5 rounded-full px-2 text-[11.5px] font-medium ring-1 ring-inset whitespace-nowrap", tones[tone], className)}>
      {dot && <span className="size-1.5 rounded-full bg-current" />}
      {children}
    </span>
  );
}

export function Card({ children, className, pad = true }: { children: ReactNode; className?: string; pad?: boolean }) {
  return <div className={cx("rounded-lg border border-line bg-surface", pad && "p-4", className)}>{children}</div>;
}

export function CardHeader({ title, action, sub }: { title: ReactNode; action?: ReactNode; sub?: ReactNode }) {
  return (
    <div className="flex items-center justify-between gap-3 border-b border-line px-4 py-3">
      <div className="min-w-0">
        <h3 className="text-[13.5px] font-semibold text-ink">{title}</h3>
        {sub && <p className="text-[12px] text-muted">{sub}</p>}
      </div>
      {action}
    </div>
  );
}

export function Stat({ label, value, sub, tone, href }: { label: string; value: ReactNode; sub?: ReactNode; tone?: "bad" | "warn" | "good"; href?: string }) {
  const body = (
    <>
      <div className="text-[12px] font-medium text-muted">{label}</div>
      <div className={cx("num mt-1 text-[22px] font-semibold tracking-tight", tone === "bad" ? "text-bad" : tone === "warn" ? "text-warn" : tone === "good" ? "text-good" : "text-ink")}>
        {value}
      </div>
      {sub && <div className="mt-0.5 text-[12px] text-muted">{sub}</div>}
    </>
  );
  const cls = "rounded-lg border border-line bg-surface px-4 py-3.5";
  return href ? (
    <Link href={href} className={cx(cls, "block transition-colors hover:border-line-strong hover:bg-[#fdfdfb]")}>
      {body}
    </Link>
  ) : (
    <div className={cls}>{body}</div>
  );
}

export function PageHeader({ title, sub, actions, back }: { title: ReactNode; sub?: ReactNode; actions?: ReactNode; back?: { href: string; label: string } }) {
  return (
    <div className="mb-5">
      {back && (
        <Link href={back.href} className="mb-2 inline-flex items-center gap-1 text-[12.5px] text-muted hover:text-ink">
          <ChevronLeft className="size-3.5" />
          {back.label}
        </Link>
      )}
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div className="min-w-0">
          <h1 className="text-[22px] font-semibold tracking-tight text-ink">{title}</h1>
          {sub && <div className="mt-0.5 text-[13px] text-muted">{sub}</div>}
        </div>
        {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
      </div>
    </div>
  );
}

export function Tabs<T extends string>({ value, onChange, items }: { value: T; onChange: (v: T) => void; items: { value: T; label: string; count?: number }[] }) {
  return (
    <div className="flex gap-1 overflow-x-auto rounded-lg bg-sunken p-0.5">
      {items.map((i) => (
        <button
          key={i.value}
          onClick={() => onChange(i.value)}
          className={cx(
            "flex h-7.5 items-center gap-1.5 rounded-md px-3 text-[13px] font-medium whitespace-nowrap transition-colors",
            value === i.value ? "bg-surface text-ink shadow-[0_1px_2px_rgb(0_0_0/0.08)]" : "text-muted hover:text-ink",
          )}
        >
          {i.label}
          {i.count !== undefined && <span className={cx("num text-[11.5px]", value === i.value ? "text-muted" : "text-faint")}>{i.count}</span>}
        </button>
      ))}
    </div>
  );
}

const avatarColors = ["#17624f", "#285ea8", "#a15c07", "#7a3e8e", "#b3261e", "#0f766e", "#6d5d1f", "#3f4fa0"];

export function Avatar({ name, size = 24 }: { name?: string | null; size?: number }) {
  const n = name ?? "";
  let h = 0;
  for (const c of n) h = (h * 31 + c.charCodeAt(0)) >>> 0;
  return (
    <span
      title={n}
      className="inline-grid shrink-0 place-items-center rounded-full font-semibold text-white"
      style={{ width: size, height: size, fontSize: size * 0.4, background: n ? avatarColors[h % avatarColors.length] : "#a3a097" }}
    >
      {initials(n)}
    </span>
  );
}

export function Person({ name, sub }: { name?: string | null; sub?: string | null }) {
  if (!name) return <span className="text-faint">Unassigned</span>;
  return (
    <span className="inline-flex min-w-0 items-center gap-2">
      <Avatar name={name} size={22} />
      <span className="min-w-0">
        <span className="block truncate">{name}</span>
        {sub && <span className="block truncate text-[12px] text-muted">{sub}</span>}
      </span>
    </span>
  );
}

export function Empty({ icon, title, children, action }: { icon?: ReactNode; title: string; children?: ReactNode; action?: ReactNode }) {
  return (
    <div className="flex flex-col items-center justify-center px-6 py-14 text-center">
      {icon && <div className="mb-3 grid size-10 place-items-center rounded-full bg-sunken text-muted">{icon}</div>}
      <div className="text-[14px] font-medium text-ink">{title}</div>
      {children && <div className="mt-1 max-w-sm text-[13px] text-muted">{children}</div>}
      {action && <div className="mt-4">{action}</div>}
    </div>
  );
}

export function Skeleton({ className }: { className?: string }) {
  return <div className={cx("animate-pulse rounded bg-sunken", className)} />;
}

export function TableSkeleton({ rows = 6 }: { rows?: number }) {
  return (
    <div className="divide-y divide-line">
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="flex items-center gap-4 px-4 py-3">
          <Skeleton className="h-4 w-1/3" />
          <Skeleton className="h-4 w-1/5" />
          <Skeleton className="ml-auto h-4 w-20" />
        </div>
      ))}
    </div>
  );
}

export type Column<T> = {
  key: string;
  header: ReactNode;
  cell: (row: T) => ReactNode;
  align?: "right" | "center";
  className?: string;
  hide?: "sm" | "md" | "lg";
};

const hideCls = { sm: "hidden sm:table-cell", md: "hidden md:table-cell", lg: "hidden lg:table-cell" };

export function Table<T>({
  columns,
  rows,
  rowKey,
  onRow,
  rowHref,
  empty,
  loading,
}: {
  columns: Column<T>[];
  rows?: T[];
  rowKey: (row: T) => string;
  onRow?: (row: T) => void;
  rowHref?: (row: T) => string;
  empty?: ReactNode;
  loading?: boolean;
}) {
  const router = useRouter();
  if (loading && !rows) return <TableSkeleton />;
  if (rows && rows.length === 0) return <>{empty ?? <Empty title="Nothing here yet" />}</>;
  return (
    <div className="overflow-x-auto">
      <table className="w-full border-collapse text-[13.5px]">
        <thead>
          <tr className="border-b border-line">
            {columns.map((c) => (
              <th
                key={c.key}
                className={cx(
                  "h-9 px-4 text-[11.5px] font-medium tracking-wide text-muted uppercase first:pl-4",
                  c.align === "right" ? "text-right" : c.align === "center" ? "text-center" : "text-left",
                  c.hide && hideCls[c.hide],
                  c.className,
                )}
              >
                {c.header}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y divide-line">
          {rows?.map((r) => {
            const href = rowHref?.(r);
            const clickable = !!(onRow || href);
            return (
              <tr
                key={rowKey(r)}
                onClick={onRow ? () => onRow(r) : href ? () => router.push(href) : undefined}
                className={cx(clickable && "cursor-pointer hover:bg-[#fafaf7]")}
              >
                {columns.map((c, i) => (
                  <td
                    key={c.key}
                    className={cx(
                      "h-11 px-4 align-middle",
                      c.align === "right" ? "text-right" : c.align === "center" ? "text-center" : "text-left",
                      c.hide && hideCls[c.hide],
                      c.className,
                    )}
                  >
                    {i === 0 && href ? (
                      <Link href={href} prefetch={false} onClick={(e) => e.stopPropagation()} className="font-medium text-ink hover:text-brand">
                        {c.cell(r)}
                      </Link>
                    ) : (
                      c.cell(r)
                    )}
                  </td>
                ))}
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

export function Pager({ offset, limit, total, onChange }: { offset: number; limit: number; total: number; onChange: (o: number) => void }) {
  if (total <= limit) return null;
  return (
    <div className="flex items-center justify-between border-t border-line px-4 py-2.5 text-[12.5px] text-muted">
      <span className="num">
        {offset + 1}–{Math.min(offset + limit, total)} of {total}
      </span>
      <div className="flex gap-1">
        <Button size="sm" variant="ghost" disabled={offset === 0} onClick={() => onChange(Math.max(0, offset - limit))} icon={<ChevronLeft className="size-3.5" />}>
          Prev
        </Button>
        <Button size="sm" variant="ghost" disabled={offset + limit >= total} onClick={() => onChange(offset + limit)}>
          Next
          <ChevronRight className="size-3.5" />
        </Button>
      </div>
    </div>
  );
}

function Portal({ children }: { children: ReactNode }) {
  return typeof document === "undefined" ? null : createPortal(children, document.body);
}

export function whenOpen<P extends { open: boolean }>(Body: React.ComponentType<P>) {
  function Gate(props: P) {
    return props.open ? <Body {...props} /> : null;
  }
  return Gate;
}

export function Drawer({
  open,
  onClose,
  title,
  sub,
  children,
  footer,
  width = 480,
}: {
  open: boolean;
  onClose: () => void;
  title: ReactNode;
  sub?: ReactNode;
  children: ReactNode;
  footer?: ReactNode;
  width?: number;
}) {
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open, onClose]);
  if (!open) return null;
  return (
    <Portal>
      <div className="fixed inset-0 z-50 flex justify-end">
        <div className="animate-fade absolute inset-0 bg-ink/25" onClick={onClose} />
        <div className="animate-drawer relative flex h-full w-full flex-col bg-surface shadow-drawer" style={{ maxWidth: width }} role="dialog" aria-modal="true">
          <div className="flex items-start justify-between gap-3 border-b border-line px-5 py-4">
            <div className="min-w-0">
              <h2 className="text-[16px] font-semibold text-ink">{title}</h2>
              {sub && <div className="mt-0.5 text-[12.5px] text-muted">{sub}</div>}
            </div>
            <button onClick={onClose} className="-mr-1 rounded-md p-1 text-muted hover:bg-sunken hover:text-ink" aria-label="Close">
              <X className="size-4" />
            </button>
          </div>
          <div className="flex-1 overflow-y-auto px-5 py-4">{children}</div>
          {footer && <div className="flex items-center justify-end gap-2 border-t border-line bg-[#fbfbf9] px-5 py-3">{footer}</div>}
        </div>
      </div>
    </Portal>
  );
}

export function Modal({ open, onClose, title, children, footer }: { open: boolean; onClose: () => void; title: ReactNode; children: ReactNode; footer?: ReactNode }) {
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open, onClose]);
  if (!open) return null;
  return (
    <Portal>
      <div className="fixed inset-0 z-50 grid place-items-center p-4">
        <div className="animate-fade absolute inset-0 bg-ink/25" onClick={onClose} />
        <div className="animate-pop relative w-full max-w-md rounded-xl bg-surface shadow-pop" role="dialog" aria-modal="true">
          <div className="px-5 pt-5 pb-1 text-[15px] font-semibold">{title}</div>
          <div className="px-5 py-3 text-[13.5px] text-ink-2">{children}</div>
          {footer && <div className="flex justify-end gap-2 px-5 pb-5 pt-2">{footer}</div>}
        </div>
      </div>
    </Portal>
  );
}

export function ErrorNote({ error }: { error?: { message: string } | null }) {
  if (!error) return null;
  return <div className="rounded-md border border-bad/25 bg-bad-soft px-3 py-2 text-[13px] text-bad">{error.message}</div>;
}

export function Progress({ value, tone = "brand" }: { value: number; tone?: "brand" | "warn" | "bad" | "good" }) {
  const c = { brand: "bg-brand", warn: "bg-warn", bad: "bg-bad", good: "bg-good" }[tone];
  return (
    <div className="h-1.5 w-full overflow-hidden rounded-full bg-sunken">
      <div className={cx("h-full rounded-full transition-[width]", c)} style={{ width: `${Math.max(0, Math.min(100, value * 100))}%` }} />
    </div>
  );
}

export function KV({ items }: { items: [ReactNode, ReactNode][] }) {
  return (
    <dl className="grid grid-cols-[minmax(110px,auto)_1fr] gap-x-4 gap-y-2.5 text-[13.5px]">
      {items.map(([k, v], i) => (
        <div key={i} className="contents">
          <dt className="text-muted">{k}</dt>
          <dd className="min-w-0 text-ink [overflow-wrap:anywhere]">{v || <span className="text-faint">—</span>}</dd>
        </div>
      ))}
    </dl>
  );
}

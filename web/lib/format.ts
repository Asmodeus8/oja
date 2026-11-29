const symbols: Record<string, string> = { NGN: "₦", USD: "$", GBP: "£", EUR: "€", GHS: "GH₵", KES: "KSh", ZAR: "R" };

export function money(minor: number | null | undefined, currency = "NGN", opts?: { compact?: boolean; sign?: boolean }) {
  const v = (minor ?? 0) / 100;
  const sym = symbols[currency] ?? `${currency} `;
  const abs = Math.abs(v);
  let body: string;
  if (opts?.compact && abs >= 1_000_000) {
    body = `${(abs / 1_000_000).toLocaleString("en-NG", { maximumFractionDigits: abs >= 10_000_000 ? 1 : 2 })}M`;
  } else if (opts?.compact && abs >= 10_000) {
    body = `${(abs / 1_000).toLocaleString("en-NG", { maximumFractionDigits: 0 })}k`;
  } else {
    body = abs.toLocaleString("en-NG", { minimumFractionDigits: opts?.compact ? 0 : 2, maximumFractionDigits: opts?.compact ? 0 : 2 });
  }
  const neg = v < 0 ? "−" : opts?.sign && v > 0 ? "+" : "";
  return `${neg}${sym}${body}`;
}

export function toMinor(major: string | number) {
  const n = typeof major === "number" ? major : Number(String(major).replace(/[^0-9.\-]/g, ""));
  return Number.isFinite(n) ? Math.round(n * 100) : 0;
}

export function toMajor(minor: number | null | undefined) {
  return ((minor ?? 0) / 100).toString();
}

const dayFmt = new Intl.DateTimeFormat("en-GB", { day: "numeric", month: "short", year: "numeric" });
const shortFmt = new Intl.DateTimeFormat("en-GB", { day: "numeric", month: "short" });
const timeFmt = new Intl.DateTimeFormat("en-GB", { hour: "2-digit", minute: "2-digit" });

function parse(d: string | Date) {
  if (d instanceof Date) return d;
  return /^\d{4}-\d{2}-\d{2}$/.test(d) ? new Date(`${d}T00:00:00`) : new Date(d);
}

export function date(d?: string | null, short = false) {
  if (!d) return "—";
  const v = parse(d);
  return short && v.getFullYear() === new Date().getFullYear() ? shortFmt.format(v) : dayFmt.format(v);
}

export function time(d?: string | null) {
  return d ? timeFmt.format(parse(d)) : "—";
}

export function dateTime(d?: string | null) {
  return d ? `${date(d, true)}, ${time(d)}` : "—";
}

export function relative(d?: string | null) {
  if (!d) return "—";
  const diff = parse(d).getTime() - Date.now();
  const abs = Math.abs(diff);
  const rtf = new Intl.RelativeTimeFormat("en", { numeric: "auto" });
  if (abs < 60_000) return "just now";
  if (abs < 3_600_000) return rtf.format(Math.round(diff / 60_000), "minute");
  if (abs < 86_400_000) return rtf.format(Math.round(diff / 3_600_000), "hour");
  if (abs < 30 * 86_400_000) return rtf.format(Math.round(diff / 86_400_000), "day");
  return date(d, true);
}

export function today() {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

export function addDays(iso: string, n: number) {
  const d = parse(iso);
  d.setDate(d.getDate() + n);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

export function minutes(m: number) {
  const h = Math.floor(m / 60);
  const r = m % 60;
  if (!h) return `${r}m`;
  return r ? `${h}h ${r}m` : `${h}h`;
}

export function initials(name?: string | null) {
  if (!name) return "?";
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((p) => p[0]!.toUpperCase())
    .join("");
}

export function label(s?: string | null) {
  if (!s) return "";
  const t = s.replace(/_/g, " ");
  return t.charAt(0).toUpperCase() + t.slice(1);
}

export function pct(n: number) {
  return `${Math.round(n * 100)}%`;
}

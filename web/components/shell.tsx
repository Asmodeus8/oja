"use client";

import {
  BookOpen,
  Briefcase,
  ChevronsUpDown,
  FolderKanban,
  Headset,
  Home,
  LogOut,
  Menu,
  Settings,
  Users,
  Check,
  X,
} from "lucide-react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from "react";
import { api, useQuery, type List } from "@/lib/api";
import type { Me, Member, Org, Role } from "@/lib/types";
import { Avatar, cx, Select, Skeleton } from "./ui";

type OrgCtx = {
  org: Org;
  me: Me;
  members: Member[];
  path: (p: string) => string;
  href: (p: string) => string;
  can: (r: Role) => boolean;
  toast: (msg: string, tone?: "good" | "bad") => void;
};

const Ctx = createContext<OrgCtx | null>(null);

export function useOrg() {
  const c = useContext(Ctx);
  if (!c) throw new Error("useOrg outside OrgShell");
  return c;
}

const rank: Record<Role, number> = { member: 1, admin: 2, owner: 3 };

const nav = [
  { label: "Home", icon: Home, href: "", match: /^$/ },
  {
    label: "CRM",
    icon: Briefcase,
    href: "/crm",
    items: [
      { label: "Pipeline", href: "/crm" },
      { label: "Companies", href: "/crm/companies" },
      { label: "Contacts", href: "/crm/contacts" },
      { label: "Activities", href: "/crm/activities" },
    ],
  },
  {
    label: "Books",
    icon: BookOpen,
    href: "/books",
    items: [
      { label: "Overview", href: "/books" },
      { label: "Invoices", href: "/books/invoices" },
      { label: "Quotes", href: "/books/quotes" },
      { label: "Expenses", href: "/books/expenses" },
      { label: "Items", href: "/books/items" },
      { label: "Reports", href: "/books/reports" },
      { label: "Journal", href: "/books/journal" },
    ],
  },
  {
    label: "Projects",
    icon: FolderKanban,
    href: "/projects",
    items: [
      { label: "All projects", href: "/projects" },
      { label: "My tasks", href: "/projects/my-tasks" },
    ],
  },
  { label: "Desk", icon: Headset, href: "/desk" },
  {
    label: "People",
    icon: Users,
    href: "/people",
    items: [
      { label: "Directory", href: "/people" },
      { label: "Leave", href: "/people/leave" },
      { label: "Attendance", href: "/people/attendance" },
    ],
  },
  { label: "Settings", icon: Settings, href: "/settings" },
] as const;

function Sidebar({ orgId, me, org, onNavigate }: { orgId: string; me: Me; org: Org; onNavigate?: () => void }) {
  const pathname = usePathname();
  const router = useRouter();
  const rel = pathname.replace(`/o/${orgId}`, "");
  const [switcher, setSwitcher] = useState(false);
  const isActive = (href: string, exact = false) => (href === "" ? rel === "" || rel === "/" : exact ? rel === href : rel === href || rel.startsWith(href + "/"));

  async function signOut() {
    await api("/auth/logout", { method: "POST" }).catch(() => {});
    router.push("/login");
  }

  return (
    <div className="flex h-full flex-col">
      <div className="relative px-3 pt-3 pb-2">
        <button
          onClick={() => setSwitcher((s) => !s)}
          className="flex w-full items-center gap-2.5 rounded-lg px-2 py-2 text-left hover:bg-white/60"
        >
          <span className="grid size-7.5 shrink-0 place-items-center rounded-md bg-brand text-[13px] font-bold text-white">{org.name[0]}</span>
          <span className="min-w-0 flex-1">
            <span className="block truncate text-[13.5px] font-semibold text-ink">{org.name}</span>
            <span className="block text-[11.5px] text-muted capitalize">{org.role}</span>
          </span>
          <ChevronsUpDown className="size-3.5 text-faint" />
        </button>
        {switcher && (
          <div className="animate-pop absolute inset-x-3 top-full z-20 mt-1 rounded-lg border border-line bg-surface p-1 shadow-pop">
            {me.orgs.map((o) => (
              <Link
                key={o.id}
                href={`/o/${o.id}`}
                onClick={() => setSwitcher(false)}
                className="flex items-center gap-2 rounded-md px-2 py-1.5 text-[13px] hover:bg-sunken"
              >
                <span className="min-w-0 flex-1 truncate">{o.name}</span>
                {o.id === orgId && <Check className="size-3.5 text-brand" />}
              </Link>
            ))}
            <Link href="/signup?new=1" className="block rounded-md px-2 py-1.5 text-[13px] text-muted hover:bg-sunken hover:text-ink">
              New organisation
            </Link>
          </div>
        )}
      </div>
      <nav className="flex-1 space-y-0.5 overflow-y-auto px-3 pb-3">
        {nav.map((n) => {
          const active = isActive(n.href);
          const Icon = n.icon;
          return (
            <div key={n.label}>
              <Link
                href={`/o/${orgId}${n.href}`}
                onClick={onNavigate}
                className={cx(
                  "flex h-8 items-center gap-2.5 rounded-md px-2.5 text-[13.5px] font-medium transition-colors",
                  active ? "bg-surface text-ink shadow-[0_1px_2px_rgb(0_0_0/0.06)] ring-1 ring-line" : "text-ink-2 hover:bg-white/60 hover:text-ink",
                )}
              >
                <Icon className={cx("size-4", active ? "text-brand" : "text-muted")} strokeWidth={2} />
                {n.label}
              </Link>
              {"items" in n && active && (
                <div className="my-1 ml-[17px] space-y-px border-l border-line-strong/70 pl-2.5">
                  {n.items.map((s) => (
                    <Link
                      key={s.href}
                      href={`/o/${orgId}${s.href}`}
                      onClick={onNavigate}
                      className={cx(
                        "block rounded-md px-2 py-1 text-[13px] transition-colors",
                        isActive(s.href, s.href === n.href) || (s.href !== n.href && isActive(s.href))
                          ? "font-medium text-brand"
                          : "text-muted hover:text-ink",
                      )}
                    >
                      {s.label}
                    </Link>
                  ))}
                </div>
              )}
            </div>
          );
        })}
      </nav>
      <div className="flex items-center gap-2.5 border-t border-line px-4 py-3">
        <Avatar name={me.user.name} size={28} />
        <div className="min-w-0 flex-1">
          <div className="truncate text-[13px] font-medium">{me.user.name}</div>
          <div className="truncate text-[11.5px] text-muted">{me.user.email}</div>
        </div>
        <button onClick={signOut} className="rounded-md p-1.5 text-muted hover:bg-white/60 hover:text-ink" title="Sign out" aria-label="Sign out">
          <LogOut className="size-4" />
        </button>
      </div>
    </div>
  );
}

type Toast = { id: number; msg: string; tone: "good" | "bad" };
let toastSeq = 0;

export function OrgShell({ orgId, children }: { orgId: string; children: ReactNode }) {
  const me = useQuery<Me>("/me");
  const org = useQuery<Org>(`/orgs/${orgId}/`);
  const members = useQuery<List<Member>>(`/orgs/${orgId}/members`);
  const [mobile, setMobile] = useState(false);
  const [toasts, setToasts] = useState<Toast[]>([]);

  const toast = useCallback((msg: string, tone: "good" | "bad" = "good") => {
    const id = ++toastSeq;
    setToasts((t) => [...t, { id, msg, tone }]);
    setTimeout(() => setToasts((t) => t.filter((x) => x.id !== id)), 3200);
  }, []);

  const value = useMemo<OrgCtx | null>(() => {
    if (!me.data || !org.data) return null;
    const o = org.data;
    return {
      org: o,
      me: me.data,
      members: members.data?.items ?? [],
      path: (p) => `/orgs/${orgId}${p}`,
      href: (p) => `/o/${orgId}${p}`,
      can: (r) => rank[o.role] >= rank[r],
      toast,
    };
  }, [me.data, org.data, members.data, orgId, toast]);

  if (org.error?.status === 404) {
    return (
      <div className="grid min-h-screen place-items-center text-center">
        <div>
          <div className="text-[15px] font-medium">This organisation isn&apos;t available</div>
          <Link href="/" className="mt-2 inline-block text-brand hover:underline">
            Go to your organisations
          </Link>
        </div>
      </div>
    );
  }

  if (!value) {
    return (
      <div className="flex min-h-screen">
        <div className="hidden w-60 border-r border-line bg-[#efede7] p-4 lg:block">
          <Skeleton className="h-9 w-full" />
          <div className="mt-6 space-y-2">
            {Array.from({ length: 7 }).map((_, i) => (
              <Skeleton key={i} className="h-7 w-full" />
            ))}
          </div>
        </div>
        <div className="flex-1 p-8">
          <Skeleton className="h-7 w-48" />
          <div className="mt-6 grid grid-cols-2 gap-3 lg:grid-cols-4">
            {Array.from({ length: 4 }).map((_, i) => (
              <Skeleton key={i} className="h-22" />
            ))}
          </div>
        </div>
      </div>
    );
  }

  return (
    <Ctx.Provider value={value}>
      <div className="flex min-h-screen">
        <aside className="no-print sticky top-0 hidden h-screen w-60 shrink-0 border-r border-line bg-[#efede7] lg:block">
          <Sidebar orgId={orgId} me={value.me} org={value.org} />
        </aside>
        {mobile && (
          <div className="fixed inset-0 z-40 lg:hidden">
            <div className="animate-fade absolute inset-0 bg-ink/25" onClick={() => setMobile(false)} />
            <div className="animate-drawer absolute inset-y-0 left-0 w-64 bg-[#efede7] shadow-pop">
              <button onClick={() => setMobile(false)} className="absolute top-4 right-3 z-10 rounded-md p-1 text-muted" aria-label="Close menu">
                <X className="size-4" />
              </button>
              <Sidebar orgId={orgId} me={value.me} org={value.org} onNavigate={() => setMobile(false)} />
            </div>
          </div>
        )}
        <div className="min-w-0 flex-1">
          <div className="no-print sticky top-0 z-30 flex h-12 items-center gap-3 border-b border-line bg-canvas/90 px-4 backdrop-blur lg:hidden">
            <button onClick={() => setMobile(true)} className="-ml-1 rounded-md p-1.5 text-ink-2 hover:bg-sunken" aria-label="Open menu">
              <Menu className="size-4.5" />
            </button>
            <span className="truncate text-[14px] font-semibold">{value.org.name}</span>
          </div>
          <main className="mx-auto w-full max-w-[1400px] px-4 py-6 sm:px-6 lg:px-8 lg:py-7">{children}</main>
        </div>
      </div>
      <div className="no-print pointer-events-none fixed bottom-4 left-1/2 z-[60] flex -translate-x-1/2 flex-col items-center gap-2">
        {toasts.map((t) => (
          <div
            key={t.id}
            className={cx(
              "animate-pop pointer-events-auto flex items-center gap-2 rounded-lg px-3.5 py-2 text-[13px] font-medium shadow-pop",
              t.tone === "good" ? "bg-ink text-white" : "bg-bad text-white",
            )}
          >
            {t.tone === "good" && <Check className="size-3.5 text-[#7fd6b0]" />}
            {t.msg}
          </div>
        ))}
      </div>
    </Ctx.Provider>
  );
}

export function MemberSelect({ value, onChange, allowEmpty = true, emptyLabel = "Unassigned" }: { value: string | null | undefined; onChange: (v: string | null) => void; allowEmpty?: boolean; emptyLabel?: string }) {
  const { members } = useOrg();
  return (
    <Select value={value ?? ""} onChange={(e) => onChange(e.target.value || null)}>
      {allowEmpty && <option value="">{emptyLabel}</option>}
      {members.map((m) => (
        <option key={m.user_id} value={m.user_id}>
          {m.name}
        </option>
      ))}
    </Select>
  );
}

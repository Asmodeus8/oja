"use client";

import Link from "next/link";
import type { ReactNode } from "react";

export function AuthFrame({ title, sub, children, foot }: { title: string; sub: string; children: ReactNode; foot: ReactNode }) {
  return (
    <div className="grid min-h-screen lg:grid-cols-[1fr_minmax(420px,520px)]">
      <div className="relative hidden overflow-hidden bg-brand-ink lg:block">
        <div className="absolute inset-0 opacity-[0.07]" style={{ backgroundImage: "radial-gradient(#fff 1px, transparent 1px)", backgroundSize: "22px 22px" }} />
        <div className="relative flex h-full flex-col justify-between p-12 text-white">
          <Link href="/" className="flex items-center gap-2.5">
            <Logo className="size-8" />
            <span className="text-[17px] font-semibold tracking-tight">Oja</span>
          </Link>
          <div className="max-w-md">
            <p className="text-[30px] leading-[1.2] font-semibold tracking-tight">
              Your customers, money, projects, support and team, in one place you own.
            </p>
            <div className="mt-8 grid grid-cols-2 gap-x-6 gap-y-3 text-[13.5px] text-white/75">
              {["CRM and pipeline", "Invoices and accounting", "Projects and time", "Support desk with SLAs", "People and leave", "Open source, self-hosted"].map((f) => (
                <div key={f} className="flex items-center gap-2">
                  <span className="size-1.5 rounded-full bg-[#f2c14e]" />
                  {f}
                </div>
              ))}
            </div>
          </div>
          <p className="text-[12px] text-white/50">MIT licensed · Go, PostgreSQL and Next.js</p>
        </div>
      </div>
      <div className="flex items-center justify-center bg-surface px-6 py-12">
        <div className="w-full max-w-[360px]">
          <Link href="/" className="mb-10 flex items-center gap-2 lg:hidden">
            <Logo className="size-7" />
            <span className="text-[16px] font-semibold">Oja</span>
          </Link>
          <h1 className="text-[24px] font-semibold tracking-tight">{title}</h1>
          <p className="mt-1 text-[13.5px] text-muted">{sub}</p>
          <div className="mt-7">{children}</div>
          <div className="mt-6 text-[13px] text-muted">{foot}</div>
        </div>
      </div>
    </div>
  );
}

export function Logo({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 32 32" className={className} aria-hidden="true">
      <rect width="32" height="32" rx="8" fill="#17624f" />
      <circle cx="16" cy="16" r="7.5" fill="none" stroke="#fff" strokeWidth="3" />
      <circle cx="16" cy="16" r="2.2" fill="#f2c14e" />
    </svg>
  );
}

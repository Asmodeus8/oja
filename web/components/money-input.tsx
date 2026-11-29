"use client";

import { useState } from "react";
import { cx } from "./ui";

const symbols: Record<string, string> = { NGN: "₦", USD: "$", GBP: "£", EUR: "€" };

export function MoneyInput({
  value,
  onChange,
  currency = "NGN",
  invalid,
  className,
  autoFocus,
}: {
  value: number;
  onChange: (minor: number) => void;
  currency?: string;
  invalid?: boolean;
  className?: string;
  autoFocus?: boolean;
}) {
  const fmt = (minor: number) => (minor ? (minor / 100).toLocaleString("en-NG", { maximumFractionDigits: 2 }) : "");
  const [text, setText] = useState("");
  const [focused, setFocused] = useState(false);
  return (
    <div className={cx("relative", className)}>
      <span className="pointer-events-none absolute top-1/2 left-2.5 -translate-y-1/2 text-[13px] text-muted">{symbols[currency] ?? currency}</span>
      <input
        inputMode="decimal"
        autoFocus={autoFocus}
        value={focused ? text : fmt(value)}
        onFocus={() => {
          setText(fmt(value));
          setFocused(true);
        }}
        onBlur={() => setFocused(false)}
        onChange={(e) => {
          const raw = e.target.value.replace(/[^0-9.]/g, "");
          setText(e.target.value);
          const n = Number(raw);
          onChange(Number.isFinite(n) ? Math.round(n * 100) : 0);
        }}
        className={cx(
          "num h-8.5 w-full rounded-md border border-line-strong bg-surface pr-2.5 pl-7 text-right text-[13.5px] hover:border-faint focus:border-brand focus:ring-2 focus:ring-brand/15 focus:outline-none",
          invalid && "border-bad",
        )}
      />
    </div>
  );
}

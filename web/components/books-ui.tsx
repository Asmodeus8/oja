"use client";

import { label } from "@/lib/format";
import type { Doc } from "@/lib/types";
import { Badge, type Tone } from "./ui";

const tone: Record<string, Tone> = {
  draft: "neutral",
  sent: "info",
  partial: "warn",
  paid: "good",
  void: "neutral",
  accepted: "good",
  declined: "bad",
  converted: "plum",
};

export function DocStatus({ doc }: { doc: Pick<Doc, "status" | "overdue"> }) {
  if (doc.overdue) return <Badge tone="bad" dot>Overdue</Badge>;
  return (
    <Badge tone={tone[doc.status] ?? "neutral"} dot={doc.status !== "void"} className={doc.status === "void" ? "line-through" : undefined}>
      {doc.status === "partial" ? "Part paid" : label(doc.status)}
    </Badge>
  );
}

"use client";

import { notFound, useSearchParams } from "next/navigation";
import { Suspense, use } from "react";
import { DocEditor } from "@/components/doc-editor";
import { useOrg } from "@/components/shell";
import { PageHeader } from "@/components/ui";

function NewDoc({ kind }: { kind: "invoices" | "quotes" }) {
  const { href } = useOrg();
  const sp = useSearchParams();
  const single = kind === "invoices" ? "invoice" : "quote";
  return (
    <>
      <PageHeader back={{ href: href(`/books/${kind}`), label: kind === "invoices" ? "Invoices" : "Quotes" }} title={`New ${single}`} />
      <DocEditor kind={single} defaults={{ company_id: sp.get("company_id") || null, deal_id: sp.get("deal_id") || null }} />
    </>
  );
}

export default function NewDocPage({ params }: { params: Promise<{ kind: string }> }) {
  const { kind } = use(params);
  if (kind !== "invoices" && kind !== "quotes") notFound();
  return (
    <Suspense>
      <NewDoc kind={kind} />
    </Suspense>
  );
}

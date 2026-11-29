"use client";

import { notFound } from "next/navigation";
import { use } from "react";
import { DocEditor } from "@/components/doc-editor";
import { useOrg } from "@/components/shell";
import { PageHeader, Skeleton } from "@/components/ui";
import { useQuery } from "@/lib/api";
import type { Doc } from "@/lib/types";

export default function EditDocPage({ params }: { params: Promise<{ kind: string; id: string }> }) {
  const { kind, id } = use(params);
  const { path, href } = useOrg();
  const doc = useQuery<Doc>(kind === "invoices" || kind === "quotes" ? path(`/books/${kind}/${id}`) : null);
  if (kind !== "invoices" && kind !== "quotes") notFound();
  if (!doc.data) return <Skeleton className="h-60" />;
  return (
    <>
      <PageHeader back={{ href: href(`/books/${kind}/${id}`), label: doc.data.number }} title={`Edit ${doc.data.number}`} />
      <DocEditor kind={doc.data.kind} doc={doc.data} />
    </>
  );
}

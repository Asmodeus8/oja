"use client";

import { use } from "react";
import { OrgShell } from "@/components/shell";

export default function OrgLayout({ children, params }: { children: React.ReactNode; params: Promise<{ org: string }> }) {
  const { org } = use(params);
  return <OrgShell orgId={org}>{children}</OrgShell>;
}

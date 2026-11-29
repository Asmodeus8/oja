"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { api } from "@/lib/api";
import type { Me } from "@/lib/types";

export default function Root() {
  const router = useRouter();
  useEffect(() => {
    api<Me>("/me")
      .then((me) => router.replace(me.orgs[0] ? `/o/${me.orgs[0].id}` : "/signup"))
      .catch(() => router.replace("/login"));
  }, [router]);
  return <div className="min-h-screen" />;
}

"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useEffect, useState } from "react";
import { AuthFrame } from "@/components/auth";
import { Button, ErrorNote, Field, Input } from "@/components/ui";
import { api, useMutation } from "@/lib/api";
import type { Me } from "@/lib/types";

function LoginForm() {
  const router = useRouter();
  const params = useSearchParams();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [demo, setDemo] = useState(false);
  const login = useMutation(async (e: string, p: string) => {
    await api("/auth/login", { body: { email: e, password: p } });
    const me = await api<Me>("/me");
    const next = params.get("next");
    router.push(next && next.startsWith("/o/") ? next : me.orgs[0] ? `/o/${me.orgs[0].id}` : "/signup?new=1");
  });

  useEffect(() => {
    api<{ demo: boolean }>("/config").then((c) => setDemo(c.demo)).catch(() => {});
  }, []);

  return (
    <AuthFrame
      title="Sign in"
      sub="Welcome back. Pick up where your team left off."
      foot={
        <>
          New here?{" "}
          <Link href="/signup" className="font-medium text-brand hover:underline">
            Create an organisation
          </Link>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={(e) => {
          e.preventDefault();
          login.run(email, password);
        }}
      >
        {demo && (
          <button
            type="button"
            onClick={() => login.run("demo@oja.dev", "oja-demo-2026")}
            className="flex w-full items-center justify-between rounded-lg border border-brand/25 bg-brand-soft px-3.5 py-3 text-left transition-colors hover:border-brand/50"
          >
            <span>
              <span className="block text-[13.5px] font-semibold text-brand-ink">Explore the demo company</span>
              <span className="block text-[12.5px] text-brand-ink/70">Adeyemi Solar &amp; Power Ltd. Change anything, it resets every night</span>
            </span>
            <span className="shrink-0 pl-3 text-[13px] font-medium text-brand">Enter →</span>
          </button>
        )}
        <ErrorNote error={login.error} />
        <Field label="Email">
          <Input type="email" autoComplete="email" required value={email} onChange={(e) => setEmail(e.target.value)} autoFocus={!demo} />
        </Field>
        <Field label="Password">
          <Input type="password" autoComplete="current-password" required value={password} onChange={(e) => setPassword(e.target.value)} />
        </Field>
        <Button type="submit" variant="primary" className="w-full" busy={login.busy}>
          Sign in
        </Button>
      </form>
    </AuthFrame>
  );
}

export default function LoginPage() {
  return (
    <Suspense>
      <LoginForm />
    </Suspense>
  );
}

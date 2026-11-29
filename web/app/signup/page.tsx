"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { AuthFrame } from "@/components/auth";
import { Button, ErrorNote, Field, Input } from "@/components/ui";
import { api, useMutation } from "@/lib/api";

export default function SignupPage() {
  const router = useRouter();
  const [form, setForm] = useState({ name: "", email: "", password: "", org_name: "" });
  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement>) => setForm((f) => ({ ...f, [k]: e.target.value }));
  const signup = useMutation(async () => {
    const res = await api<{ org_id: string }>("/auth/signup", { body: form });
    router.push(`/o/${res.org_id}`);
  });
  const f = signup.error?.fields ?? {};

  return (
    <AuthFrame
      title="Create your organisation"
      sub="Free and open source. Your data stays in your database."
      foot={
        <>
          Already have an account?{" "}
          <Link href="/login" className="font-medium text-brand hover:underline">
            Sign in
          </Link>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={(e) => {
          e.preventDefault();
          signup.run();
        }}
      >
        {signup.error && !Object.keys(f).length && <ErrorNote error={signup.error} />}
        <Field label="Your name" error={f.name}>
          <Input value={form.name} onChange={set("name")} autoComplete="name" autoFocus invalid={!!f.name} />
        </Field>
        <Field label="Work email" error={f.email}>
          <Input type="email" value={form.email} onChange={set("email")} autoComplete="email" invalid={!!f.email} />
        </Field>
        <Field label="Password" error={f.password} hint="At least 8 characters">
          <Input type="password" value={form.password} onChange={set("password")} autoComplete="new-password" invalid={!!f.password} />
        </Field>
        <Field label="Organisation name" error={f.org_name}>
          <Input value={form.org_name} onChange={set("org_name")} placeholder="Acme Ltd" invalid={!!f.org_name} />
        </Field>
        <Button type="submit" variant="primary" className="w-full" busy={signup.busy}>
          Create organisation
        </Button>
      </form>
    </AuthFrame>
  );
}

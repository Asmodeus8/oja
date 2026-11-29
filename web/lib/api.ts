"use client";

import { useCallback, useEffect, useState, useSyncExternalStore } from "react";

export class ApiError extends Error {
  status: number;
  code: string;
  fields: Record<string, string>;
  constructor(status: number, code: string, message: string, fields?: Record<string, string>) {
    super(message);
    this.status = status;
    this.code = code;
    this.fields = fields ?? {};
  }
}

export async function api<T = unknown>(path: string, init?: { method?: string; body?: unknown }): Promise<T> {
  const res = await fetch(`/api${path}`, {
    method: init?.method ?? (init?.body !== undefined ? "POST" : "GET"),
    headers: init?.body !== undefined ? { "Content-Type": "application/json" } : undefined,
    body: init?.body !== undefined ? JSON.stringify(init.body) : undefined,
    credentials: "same-origin",
  });
  if (res.status === 204) return undefined as T;
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const e = data?.error ?? {};
    if (res.status === 401 && typeof window !== "undefined" && !location.pathname.startsWith("/login") && !location.pathname.startsWith("/signup")) {
      window.location.assign(`/login?next=${encodeURIComponent(location.pathname + location.search)}`);
    }
    throw new ApiError(res.status, e.code ?? "error", e.message ?? "Something went wrong", e.fields);
  }
  return data as T;
}

type Entry = { data?: unknown; error?: ApiError; promise?: Promise<unknown>; at: number };
const cache = new Map<string, Entry>();
const listeners = new Set<() => void>();
let version = 0;

function emit() {
  version++;
  listeners.forEach((l) => l());
}

function load(key: string) {
  const existing = cache.get(key);
  if (existing?.promise) return existing.promise;
  const entry: Entry = { ...existing, at: existing?.at ?? 0 };
  entry.promise = api(key)
    .then((data) => {
      cache.set(key, { data, at: Date.now() });
      emit();
    })
    .catch((error: ApiError) => {
      cache.set(key, { ...cache.get(key), error, promise: undefined, at: Date.now() });
      emit();
    });
  cache.set(key, entry);
  return entry.promise;
}

export function invalidate(prefix: string) {
  for (const key of [...cache.keys()]) {
    if (key.startsWith(prefix)) {
      const e = cache.get(key)!;
      cache.set(key, { data: e.data, at: 0 });
      if (listeners.size) load(key);
    }
  }
}

export function useQuery<T>(key: string | null) {
  useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => version,
    () => version,
  );
  useEffect(() => {
    if (!key) return;
    const e = cache.get(key);
    if (!e || (!e.promise && Date.now() - e.at > 15000)) load(key);
  }, [key]);
  const entry = key ? cache.get(key) : undefined;
  const reload = useCallback(() => {
    if (key) {
      const e = cache.get(key);
      cache.set(key, { data: e?.data, at: 0 });
      return load(key);
    }
  }, [key]);
  return {
    data: entry?.data as T | undefined,
    error: entry?.error,
    loading: !!key && entry?.data === undefined && !entry?.error,
    reload,
  };
}

export function useMutation<A extends unknown[], R>(fn: (...args: A) => Promise<R>) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const run = async (...args: A): Promise<R | undefined> => {
    setBusy(true);
    setError(null);
    try {
      return await fn(...args);
    } catch (e) {
      setError(e instanceof ApiError ? e : new ApiError(0, "network", "Couldn't reach the server"));
      return undefined;
    } finally {
      setBusy(false);
    }
  };
  return { run, busy, error, setError };
}

export type List<T> = { items: T[]; total: number };

export function useNow(every = 30_000) {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const id = setInterval(() => setNow(Date.now()), every);
    return () => clearInterval(id);
  }, [every]);
  return now;
}

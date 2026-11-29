"use client";

import { useEffect, useState } from "react";
import { useQuery, type List } from "./api";

export function useList<T>(base: string, params: Record<string, string | undefined> = {}, limit = 50) {
  const [q, setQ] = useState("");
  const [debounced, setDebounced] = useState("");
  useEffect(() => {
    const t = setTimeout(() => setDebounced(q), 250);
    return () => clearTimeout(t);
  }, [q]);
  const extra = Object.entries(params)
    .filter(([, v]) => v)
    .map(([k, v]) => `&${k}=${encodeURIComponent(v!)}`)
    .join("");
  const key = `${extra}|${debounced}`;
  const [page, setPage] = useState({ key, offset: 0 });
  const offset = page.key === key ? page.offset : 0;
  const setOffset = (o: number) => setPage({ key, offset: o });
  const sep = base.includes("?") ? "&" : "?";
  const res = useQuery<List<T>>(`${base}${sep}limit=${limit}&offset=${offset}&q=${encodeURIComponent(debounced)}${extra}`);
  return { ...res, q, setQ, offset, setOffset, limit };
}

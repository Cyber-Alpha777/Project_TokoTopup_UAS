"use client";

import { useCallback, useEffect, useRef, useState } from "react";

/**
 * Mengambil data dari API. `key` menandai permintaan (ubah key = ambil ulang);
 * `reload()` mengambil ulang tanpa mengosongkan data lama.
 * `loading` hanya true selama belum ada hasil untuk key yang sedang dipakai.
 */
export function useFetch<T>(key: string, fn: () => Promise<T>, enabled = true) {
  const [res, setRes] = useState<{ key: string; data?: T; error?: Error } | null>(null);
  const [tick, setTick] = useState(0);
  const fnRef = useRef(fn);
  useEffect(() => { fnRef.current = fn; });

  useEffect(() => {
    if (!enabled) return;
    let alive = true;
    fnRef.current().then(
      (data) => { if (alive) setRes({ key, data }); },
      (e: unknown) => { if (alive) setRes({ key, error: e instanceof Error ? e : new Error("Gagal memuat data") }); },
    );
    return () => { alive = false; };
  }, [key, tick, enabled]);

  const reload = useCallback(() => setTick((t) => t + 1), []);
  const current = res?.key === key ? res : null;
  return { data: current?.data, error: current?.error, loading: enabled && !current, reload };
}
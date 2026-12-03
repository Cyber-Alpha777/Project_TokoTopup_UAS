"use client";

import { useState } from "react";
import Link from "next/link";
import { fmtDate, idr } from "@/lib/games";
import { api, type OrderStatus } from "@/lib/api";
import { useSession } from "@/lib/session";
import { useFetch } from "@/lib/useFetch";

const statusStyle: Record<OrderStatus, [string, string]> = {
  completed: ["Berhasil", "bg-green-100 text-green-700 dark:bg-green-900/40 dark:text-green-300"],
  pending: ["Menunggu", "bg-yellow-100 text-yellow-700 dark:bg-yellow-900/40 dark:text-yellow-300"],
  sending: ["Diproses", "bg-blue-100 text-blue-700 dark:bg-blue-900/40 dark:text-blue-300"],
  cancelled: ["Dibatalkan", "bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300"],
};

const selectCls = "rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm dark:border-gray-600 dark:bg-gray-800";
const PAGE_SIZE = 8;

export default function Riwayat() {
  const { user, loading: sessionLoading } = useSession();
  const isMember = user?.role === "member";
  const [status, setStatus] = useState<OrderStatus | "">("");
  const [page, setPage] = useState(1);

  const res = useFetch(
    `orders-${status}-${page}`,
    () => api.orders.list({ status: status || undefined, page, page_size: PAGE_SIZE }),
    isMember,
  );

  if (sessionLoading) return <p className="text-center text-gray-500">Memuat...</p>;
  if (!isMember) {
    return (
      <div className="vs-card mx-auto max-w-md p-8 text-center">
        <p className="text-lg font-bold">Halaman khusus Member</p>
        <p className="mt-1 text-sm text-gray-500">Masuk dengan akun Member untuk melihat riwayat transaksi.</p>
        <Link href="/login" className="mt-4 inline-block rounded-lg bg-indigo-600 px-5 py-2 text-sm font-semibold text-white">Masuk</Link>
      </div>
    );
  }

  const list = res.data?.data ?? [];
  const total = res.data?.total ?? 0;
  const pages = Math.max(1, Math.ceil(total / PAGE_SIZE));

  return (
    <div>
      <h1 className="text-3xl font-extrabold">Riwayat</h1>
      <p className="mt-1 text-sm text-gray-500">Semua transaksi top-up akunmu.</p>

      <div className="mt-6 flex flex-wrap gap-3">
        <select value={status} onChange={(e) => { setStatus(e.target.value as OrderStatus | ""); setPage(1); }} className={selectCls} aria-label="Status">
          <option value="">Semua Status</option>
          {(Object.keys(statusStyle) as OrderStatus[]).map((s) => <option key={s} value={s}>{statusStyle[s][0]}</option>)}
        </select>
        {status && <button onClick={() => { setStatus(""); setPage(1); }} className="text-sm font-semibold text-indigo-600">Reset</button>}
      </div>

      {res.loading ? (
        <p className="mt-8 text-center text-gray-500">Memuat riwayat...</p>
      ) : res.error ? (
        <div className="vs-card mt-8 p-10 text-center">
          <p className="font-bold">Riwayat gagal dimuat</p>
          <p className="mt-1 text-sm text-gray-500">{res.error.message}</p>
          <button onClick={res.reload} className="mt-4 rounded-lg bg-indigo-600 px-5 py-2 text-sm font-semibold text-white">Coba lagi</button>
        </div>
      ) : list.length === 0 ? (
        <div className="vs-card mt-8 p-12 text-center">
          <p className="text-4xl">🧾</p>
          <p className="mt-3 text-lg font-bold">{status ? "Tidak ada transaksi dengan status ini" : "Belum ada transaksi"}</p>
          <p className="mt-1 text-sm text-gray-500">{status ? "Ubah filter untuk melihat transaksi lain." : "Top-up pertamamu akan muncul di sini."}</p>
          <Link href="/katalog" className="mt-4 inline-block rounded-lg bg-indigo-600 px-5 py-2 text-sm font-semibold text-white">Mulai Top Up</Link>
        </div>
      ) : (
        <>
          <ul className="mt-6 space-y-3">
            {list.map((o) => (
              <li key={o.id} className="vs-card flex flex-wrap items-center gap-4 p-4">
                <div className="min-w-0 flex-1">
                  <p className="font-bold">{o.game_name ?? "Game"}</p>
                  <p className="text-sm text-gray-500">{o.product_label ?? "-"} · #{o.id}</p>
                  <p className="text-xs text-gray-400">{fmtDate(new Date(o.created_at).getTime())}</p>
                </div>
                <span className={`rounded-full px-3 py-1 text-xs font-semibold ${statusStyle[o.status][1]}`}>{statusStyle[o.status][0]}</span>
                <p className="w-28 text-right font-bold">{idr(o.price)}</p>
                <Link href={`/riwayat/${o.id}`} className="rounded-lg border border-gray-300 px-4 py-1.5 text-sm font-semibold hover:border-indigo-500 hover:text-indigo-600 dark:border-gray-600">Detail</Link>
              </li>
            ))}
          </ul>
          <div className="mt-6 flex items-center justify-between text-sm text-gray-500">
            <span>Halaman {page} dari {pages} · {total} transaksi</span>
            <div className="flex gap-2">
              <button disabled={page <= 1} onClick={() => setPage(page - 1)} className="rounded-lg border border-gray-300 px-3 py-1.5 font-semibold disabled:opacity-40 dark:border-gray-600">‹ Sebelumnya</button>
              <button disabled={page >= pages} onClick={() => setPage(page + 1)} className="rounded-lg border border-gray-300 px-3 py-1.5 font-semibold disabled:opacity-40 dark:border-gray-600">Berikutnya ›</button>
            </div>
          </div>
        </>
      )}
    </div>
  );
}
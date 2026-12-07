"use client";

import { useState } from "react";
import Link from "next/link";
import { dayKey, idr } from "@/lib/games";
import { type AdminOrder, type OrderStatus } from "@/lib/api";
import { fetchAllOrders } from "@/lib/adminData";
import { useNow } from "@/lib/store";
import { useFetch } from "@/lib/useFetch";
import { ErrorBox, Loading } from "./state";
import { PageHeader, Pill } from "./ui";

export const statusMeta: Record<OrderStatus, { label: string; tone: "green" | "yellow" | "red" | "blue" }> = {
  completed: { label: "Berhasil", tone: "green" },
  pending: { label: "Pending", tone: "yellow" },
  sending: { label: "Diproses", tone: "blue" },
  cancelled: { label: "Dibatalkan", tone: "red" },
};
const DAY = 86400000;
const DAYS = ["Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"];

const delta = (cur: number, prev: number) =>
  prev > 0 ? `${cur >= prev ? "+" : "-"}${Math.abs(Math.round(((cur - prev) / prev) * 100))}% dari periode sebelumnya` : "Belum ada pembanding";

const at = (o: AdminOrder) => new Date(o.created_at).getTime();

export default function Dashboard() {
  const now = useNow();
  const [range, setRange] = useState(7);
  const res = useFetch("dash-orders", () => fetchAllOrders());

  const select = (
    <select value={range} onChange={(e) => setRange(Number(e.target.value))} aria-label="Rentang waktu"
      className="rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm dark:border-gray-600 dark:bg-gray-800">
      <option value={7}>7 Hari Terakhir</option>
      <option value={30}>30 Hari Terakhir</option>
    </select>
  );
  if (now === 0 || res.loading) return <><PageHeader title="Dashboard Admin" sub="Ringkasan penjualan" right={select} /><Loading /></>;
  if (res.error) return <><PageHeader title="Dashboard Admin" sub="Ringkasan penjualan" /><ErrorBox error={res.error} onRetry={res.reload} /></>;

  const orders = res.data ?? [];
  const inRange = (t: number, from: number) => t > now - from * DAY && t <= now;
  const cur = orders.filter((o) => inRange(at(o), range));
  const prev = orders.filter((o) => at(o) > now - 2 * range * DAY && at(o) <= now - range * DAY);
  const sales = (list: AdminOrder[]) => list.filter((o) => o.status === "completed").reduce((a, o) => a + o.price, 0);

  const pending = orders.filter((o) => o.status === "pending").length;
  const sending = orders.filter((o) => o.status === "sending").length;

  // grafik per hari
  const bars = Array.from({ length: range }, (_, i) => {
    const t = now - (range - 1 - i) * DAY;
    const key = dayKey(t);
    const total = orders.filter((o) => o.status === "completed" && dayKey(at(o)) === key).reduce((a, o) => a + o.price, 0);
    return { label: range === 7 ? DAYS[new Date(t).getDay()] : String(new Date(t).getDate()), total };
  });
  const max = Math.max(1, ...bars.map((b) => b.total));

  // produk terlaris (per game)
  const byGame = new Map<string, number>();
  cur.filter((o) => o.status === "completed").forEach((o) => byGame.set(o.game_name ?? "-", (byGame.get(o.game_name ?? "-") ?? 0) + 1));
  const top = [...byGame].sort((a, b) => b[1] - a[1]).slice(0, 5);

  const recent = orders.slice(0, 4);

  const stats: { t: string; v: string; d: string; href?: string }[] = [
    { t: "Total Penjualan", v: idr(sales(cur)), d: delta(sales(cur), sales(prev)) },
    { t: "Jumlah Pesanan", v: String(cur.length), d: delta(cur.length, prev.length) },
    { t: "Pesanan Pending", v: String(pending), d: "Menunggu pembayaran", href: "/admin/pesanan?status=pending" },
    { t: "Perlu Diselesaikan", v: String(sending), d: "Sudah dibayar, item belum dikirim", href: "/admin/pesanan?status=sending" },
  ];

  return (
    <div>
      <PageHeader title="Dashboard Admin" sub="Ringkasan penjualan (dari pesanan terbaru, maks. 500)" right={select} />

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {stats.map((c) => {
          const body = (
            <>
              <p className="text-xs font-semibold text-gray-500">{c.t}</p>
              <p className="mt-2 text-2xl font-extrabold">{c.v}</p>
              <p className="mt-1 text-xs text-gray-500">{c.d}</p>
            </>
          );
          return c.href
            ? <Link key={c.t} href={c.href} className="vs-card p-5 transition hover:border-indigo-500">{body}</Link>
            : <div key={c.t} className="vs-card p-5">{body}</div>;
        })}
      </div>

      <div className="mt-6 grid gap-4 lg:grid-cols-[1fr_280px]">
        <section className="vs-card p-5">
          <h2 className="font-bold">Penjualan {range} Hari Terakhir</h2>
          <div className="mt-6 flex h-48 items-end gap-2" role="img" aria-label="Grafik penjualan">
            {bars.map((b, i) => (
              <div key={i} className="flex h-full min-w-0 flex-1 flex-col items-center justify-end gap-1" title={`${b.label}: ${idr(b.total)}`}>
                {/* CSS INLINE: tinggi batang mengikuti nilai penjualan */}
                <div className="w-full max-w-10 rounded-t bg-indigo-500 transition-all" style={{ height: `${Math.max((b.total / max) * 100, b.total ? 4 : 1)}%`, opacity: b.total ? 1 : 0.25 }} />
                {(range === 7 || i % 5 === 0) && <span className="text-[10px] text-gray-500">{b.label}</span>}
              </div>
            ))}
          </div>
        </section>

        <section className="vs-card p-5">
          <h2 className="font-bold">Game Terlaris</h2>
          {top.length === 0 ? <p className="mt-4 text-sm text-gray-500">Belum ada penjualan di rentang ini.</p> : (
            <ol className="mt-4 space-y-3 text-sm">
              {top.map(([name, n], i) => (
                <li key={name} className="flex justify-between gap-2"><span className="truncate">{i + 1}. {name}</span><span className="shrink-0 text-gray-500">{n} terjual</span></li>
              ))}
            </ol>
          )}
        </section>
      </div>

      <section className="vs-card mt-6 overflow-hidden">
        <div className="flex items-center justify-between p-5">
          <h2 className="font-bold">Pesanan Terbaru</h2>
          <Link href="/admin/pesanan" className="rounded-lg bg-gray-900 px-3 py-1.5 text-xs font-semibold text-white dark:bg-white dark:text-gray-900">Lihat Semua Pesanan</Link>
        </div>
        <div className="overflow-x-auto">
          <table className="ad-table">
            <thead><tr><th>No. Order</th><th>Game &amp; Produk</th><th>Pelanggan</th><th>Total</th><th>Status</th></tr></thead>
            <tbody>
              {recent.map((o) => (
                <tr key={o.id}>
                  <td><Link href={`/admin/pesanan/${o.id}`} className="font-semibold text-indigo-600 hover:underline">#{o.id}</Link></td>
                  <td>{(o.game_name ?? "-").split(":")[0]} - {o.product_label ?? "-"}</td>
                  <td>{o.buyer_name} - {o.buyer_email}</td>
                  <td className="font-semibold">{idr(o.price)}</td>
                  <td><Pill tone={statusMeta[o.status].tone}>{statusMeta[o.status].label}</Pill></td>
                </tr>
              ))}
              {recent.length === 0 && <tr><td colSpan={5} className="py-10 text-center text-gray-500">Belum ada pesanan.</td></tr>}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  );
}
"use client";

import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useParams } from "next/navigation";
import "./transaksi.css"; // CSS eksternal
import QrDummy from "./QrDummy";
import { fmtDate, idr } from "@/lib/games";
import { api, type OrderStatus as Status, type Payment } from "@/lib/api";
import { refreshPoints, useSession } from "@/lib/session";
import { useNowSec } from "@/lib/store";
import { useFetch } from "@/lib/useFetch";

const PAY_WINDOW = 60 * 60; // detik (60 menit)

const meta: Record<Status, { icon: string; title: string; ring: string; label: string }> = {
  pending: { icon: "⏳", title: "Menunggu Pembayaran", ring: "bg-yellow-100 text-yellow-700", label: "Menunggu pembayaran" },
  sending: { icon: "🚚", title: "Pesanan Diproses", ring: "bg-blue-100 text-blue-700", label: "Diproses" },
  completed: { icon: "✓", title: "Top-up Berhasil", ring: "bg-green-100 text-green-700", label: "Berhasil" },
  cancelled: { icon: "✕", title: "Pesanan Dibatalkan", ring: "bg-red-100 text-red-700", label: "Dibatalkan" },
};

const payCode = (id: number, method: string) => {
  let n = 0;
  for (const c of `${id}-${method}`) n = (n * 31 + c.charCodeAt(0)) % 100000000;
  return (method.includes("Virtual") ? "8808" : method === "Indomaret" || method === "Alfamart" ? "PAY" : "0812") + String(n).padStart(8, "0");
};

function Row({ k, v }: { k: string; v: string }) {
  return (
    <div className="flex justify-between gap-4 py-2 text-sm">
      <dt className="text-gray-500">{k}</dt>
      <dd className="text-right font-semibold">{v}</dd>
    </div>
  );
}

/** mode "status" = halaman setelah checkout, mode "detail" = detail dari Riwayat */
export default function OrderStatus({ mode }: { mode: "status" | "detail" }) {
  const { code } = useParams<{ code: string }>(); // berisi id order
  const id = Number(code);
  const { user, loading: sessionLoading } = useSession();
  const nowSec = useNowSec();
  const [busy, setBusy] = useState(false);
  const [msg, setMsg] = useState("");
  const autoCancelled = useRef(false);

  const valid = Number.isInteger(id) && id > 0 && !!user;
  const res = useFetch(`order-${id}`, () => Promise.all([api.orders.get(id), api.orders.payments(id)]), valid);
  const reload = res.reload;
  const order = res.data?.[0];
  const payments: Payment[] = res.data?.[1] ?? [];
  const waiting = [...payments].reverse().find((p) => p.status === "waiting");
  const method = (waiting ?? payments[payments.length - 1])?.method ?? "-";

  // selama belum selesai, cek status ke server tiap 5 detik
  const active = order?.status === "pending" || order?.status === "sending";
  useEffect(() => {
    if (!active) return;
    const t = setInterval(reload, 5000);
    return () => clearInterval(t);
  }, [active, reload]);

  // poin dari quest masuk saat order selesai: segarkan saldo di Navbar
  const status = order?.status;
  useEffect(() => { if (status === "completed") void refreshPoints(); }, [status]);

  const expiresAt = order ? Math.floor(new Date(order.created_at).getTime() / 1000) + PAY_WINDOW : 0;
  const left = order && nowSec ? Math.max(0, expiresAt - nowSec) : PAY_WINDOW;

  // waktu habis -> pesanan dibatalkan
  useEffect(() => {
    if (order?.status === "pending" && nowSec && nowSec >= expiresAt && !autoCancelled.current) {
      autoCancelled.current = true;
      api.orders.cancel(order.id).then(reload, reload);
    }
  }, [order, nowSec, expiresAt, reload]);

  if (sessionLoading || (valid && res.loading)) return <p className="text-center text-gray-500">Memuat pesanan...</p>;
  if (!user) {
    return (
      <div className="vs-card mx-auto max-w-md p-8 text-center">
        <p className="text-lg font-bold">Masuk dulu untuk melihat pesanan</p>
        <Link href="/login" className="mt-4 inline-block rounded-lg bg-indigo-600 px-5 py-2 text-sm font-semibold text-white">Masuk</Link>
      </div>
    );
  }
  if (!order) {
    return (
      <div className="vs-card mx-auto max-w-md p-8 text-center">
        <p className="text-lg font-bold">Pesanan tidak ditemukan</p>
        <p className="mt-1 text-sm text-gray-500">Pesanan {code} tidak ada di akunmu.</p>
        <Link href="/" className="mt-4 inline-block rounded-lg bg-indigo-600 px-5 py-2 text-sm font-semibold text-white">Kembali ke Beranda</Link>
      </div>
    );
  }

  const m = meta[order.status];
  const mm = String(Math.floor(left / 60)).padStart(2, "0");
  const ss = String(left % 60).padStart(2, "0");

  const run = async (fn: () => Promise<unknown>) => {
    setBusy(true);
    setMsg("");
    try { await fn(); reload(); } catch (e) { setMsg(e instanceof Error ? e.message : "Terjadi kesalahan."); }
    setBusy(false);
  };
  const checkPayment = () => { if (waiting) void run(() => api.payments.confirm(waiting.id)); };
  const cancelOrder = () => void run(() => api.orders.cancel(order.id));

  return (
    <div className="mx-auto grid max-w-3xl gap-6 md:grid-cols-[1fr_260px]">
      <div className="vs-card p-8">
        <div className="text-center">
          <span className={`mx-auto flex h-14 w-14 items-center justify-center rounded-full text-2xl font-bold ${m.ring}`}>{m.icon}</span>
          <h1 className="mt-3 text-2xl font-extrabold">{m.title}</h1>
          <p className="mt-1 text-sm text-gray-500">
            {order.status === "pending" && "Selesaikan pembayaran sebelum waktu habis. Pesanan otomatis batal jika waktu habis."}
            {order.status === "sending" && "Pembayaran diterima. Admin sedang memproses pengiriman item ke akun game."}
            {order.status === "completed" && "Item sudah dikirim ke akun game. Cek halaman Voucher untuk kemajuan misimu."}
            {order.status === "cancelled" && "Pesanan dibatalkan atau waktu pembayaran habis. Tidak ada item yang dikirim."}
          </p>
        </div>

        <dl className="mt-6 divide-y divide-gray-100 dark:divide-gray-700">
          <Row k="No. Pesanan" v={`#${order.id}`} />
          <Row k="Game" v={order.game_name ?? "-"} />
          <Row k="ID Pemain" v={order.zone_id ? `${order.in_game_id} (${order.zone_id})` : order.in_game_id} />
          <Row k="Item" v={order.product_label ?? "-"} />
          <Row k="Metode" v={method} />
          <Row k="Total (setelah voucher)" v={idr(order.price)} />
          <Row k="Status" v={m.label} />
          <Row k="Dibuat" v={fmtDate(new Date(order.created_at).getTime())} />
        </dl>

        {msg && <p role="alert" className="mt-4 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700 dark:bg-red-900/30 dark:text-red-300">{msg}</p>}

        <div className="mt-6 flex flex-wrap gap-3">
          {order.status === "pending" && mode === "status" && waiting && (
            <button onClick={checkPayment} disabled={busy} className="flex-1 rounded-lg bg-indigo-600 py-2.5 text-sm font-semibold text-white hover:bg-indigo-700 disabled:opacity-60">
              {busy ? "Memeriksa..." : "Cek Status Pembayaran"}
            </button>
          )}
          {order.status === "cancelled" && order.game_id && (
            <Link href={`/game/${order.game_id}`} className="flex-1 rounded-lg bg-indigo-600 py-2.5 text-center text-sm font-semibold text-white hover:bg-indigo-700">Coba Lagi</Link>
          )}
          {order.status === "completed" && mode === "status" && order.game_id && (
            <Link href={`/game/${order.game_id}`} className="flex-1 rounded-lg bg-indigo-600 py-2.5 text-center text-sm font-semibold text-white hover:bg-indigo-700">Top-up Lagi</Link>
          )}
          {mode === "detail" && (
            <Link href="/riwayat" className="flex-1 rounded-lg border border-gray-300 py-2.5 text-center text-sm font-semibold dark:border-gray-600">Kembali ke Riwayat</Link>
          )}
          <Link href="/" className="flex-1 rounded-lg border border-gray-300 py-2.5 text-center text-sm font-semibold hover:border-indigo-500 dark:border-gray-600">Kembali ke Beranda</Link>
        </div>

        {order.status === "pending" && user.role === "member" && (
          <button onClick={cancelOrder} disabled={busy} className="mt-4 w-full text-center text-xs text-gray-400 hover:text-red-500">
            Batalkan pesanan ini
          </button>
        )}
      </div>

      {order.status === "pending" && waiting && (
        <aside className="vs-card h-fit p-6 text-center">
          <p className="text-xs text-gray-500">Sisa waktu pembayaran</p>
          {/* CSS INLINE: angka hitung mundur */}
          <p className="mb-5 font-mono text-4xl font-extrabold" style={{ color: left < 300 ? "#dc2626" : "inherit" }}>{mm}:{ss}</p>
          {waiting.method === "QRIS" ? (
            <>
              <p className="mb-2 text-sm font-semibold">Kode QRIS</p>
              <div className="mx-auto" style={{ width: 176, height: 176 }}><QrDummy seed={`${order.id}-${waiting.amount}`} /></div>
              <p className="mt-3 text-xs text-gray-500">Scan untuk membayar {idr(waiting.amount)}</p>
            </>
          ) : (
            <>
              <p className="mb-2 text-sm font-semibold">{waiting.method.includes("Virtual") ? "Nomor Virtual Account" : "Kode Pembayaran"}</p>
              <p className="rounded-lg bg-gray-100 py-3 font-mono text-lg font-bold tracking-wider dark:bg-gray-700">{payCode(order.id, waiting.method)}</p>
              <p className="mt-3 text-xs text-gray-500">Bayar {idr(waiting.amount)} lewat {waiting.method}</p>
            </>
          )}
        </aside>
      )}
    </div>
  );
}
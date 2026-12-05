"use client";

import { useState } from "react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { fmtDate, idr } from "@/lib/games";
import { api, type AdminOrder, type Payment } from "@/lib/api";
import { useFetch } from "@/lib/useFetch";
import { statusMeta } from "./Dashboard";
import { ErrorBox, Loading } from "./state";
import { ErrorBanner, PageHeader, Pill, Toast, btn } from "./ui";

const payTone = { waiting: "yellow", success: "green", failed: "red" } as const;
const payLabel = { waiting: "Menunggu", success: "Berhasil", failed: "Gagal" } as const;

function Row({ k, v }: { k: string; v: string }) {
  return <div className="flex justify-between gap-4 py-2 text-sm"><dt className="text-gray-500">{k}</dt><dd className="text-right font-semibold">{v}</dd></div>;
}

export default function PesananDetail() {
  const { code } = useParams<{ code: string }>(); // berisi id order
  const id = Number(code);
  const valid = Number.isInteger(id) && id > 0;
  const res = useFetch(`admin-order-${id}`, () => Promise.all([api.admin.order(id), api.orders.payments(id)]), valid);

  if (!valid) return <NotFound />;
  if (res.loading) return <Loading />;
  if (res.error || !res.data) {
    return res.error && !/tidak ditemukan/i.test(res.error.message) ? <ErrorBox error={res.error} onRetry={res.reload} /> : <NotFound />;
  }
  return <Detail order={res.data[0]} payments={res.data[1]} reload={res.reload} />;
}

function NotFound() {
  return (
    <div className="vs-card max-w-md p-8 text-center">
      <p className="font-bold">Pesanan tidak ditemukan</p>
      <Link href="/admin/pesanan" className={`${btn.primary} mt-4 inline-block`}>Kembali ke Kelola Pesanan</Link>
    </div>
  );
}

function Detail({ order: o, payments, reload }: { order: AdminOrder; payments: Payment[]; reload: () => void }) {
  const [busy, setBusy] = useState(false);
  const [toast, setToast] = useState<string | null>(null);
  const [err, setErr] = useState("");
  const waiting = payments.find((p) => p.status === "waiting");

  const run = async (fn: () => Promise<unknown>, ok: string) => {
    setBusy(true);
    setErr("");
    try { await fn(); setToast(ok); reload(); } catch (e) { setErr(e instanceof Error ? e.message : "Terjadi kesalahan."); }
    setBusy(false);
  };

  // riwayat dari data yang tersedia: order dibuat dan pembayaran diterima
  const events = [
    { at: new Date(o.created_at).getTime(), text: "Pesanan dibuat oleh Member" },
    ...payments.filter((p) => p.paid_at).map((p) => ({ at: new Date(p.paid_at as string).getTime(), text: `Pembayaran ${p.method} diterima` })),
  ].sort((a, b) => a.at - b.at);

  return (
    <div>
      <Link href="/admin/pesanan" className={btn.link}>← Kembali ke Kelola Pesanan</Link>
      <div className="mt-3">
        <PageHeader title="Detail Pesanan" sub={`#${o.id} - ${fmtDate(new Date(o.created_at).getTime())}`}
          right={<Pill tone={statusMeta[o.status].tone}>{statusMeta[o.status].label}</Pill>} />
      </div>
      <Toast message={toast} onClose={() => setToast(null)} />
      {err && <ErrorBanner>{err}</ErrorBanner>}

      <div className="grid gap-6 lg:grid-cols-[1fr_340px]">
        <div className="space-y-6">
          <section className="vs-card p-6">
            <h2 className="mb-2 font-bold">Informasi Pesanan</h2>
            <dl className="divide-y divide-gray-100 dark:divide-gray-700">
              <Row k="Game" v={o.game_name ?? "-"} />
              <Row k="Produk" v={o.product_label ?? "-"} />
              <Row k="ID Game" v={o.zone_id ? `${o.in_game_id} (${o.zone_id})` : o.in_game_id} />
              <Row k="Pelanggan" v={`${o.buyer_name} (${o.buyer_email})`} />
              <Row k="Total bayar (setelah voucher)" v={idr(o.price)} />
            </dl>
          </section>
          <section className="vs-card p-6">
            <h2 className="mb-4 font-bold">Riwayat</h2>
            <ol className="space-y-3 border-l-2 border-gray-200 pl-5 dark:border-gray-700">
              {events.map((h, i) => (
                <li key={i} className="relative text-sm">
                  <span className="absolute -left-[27px] top-1.5 h-2.5 w-2.5 rounded-full bg-indigo-600" />
                  <span className="font-mono text-xs text-gray-500">{fmtDate(h.at)}</span> {h.text}
                </li>
              ))}
              <li className="relative text-sm">
                <span className="absolute -left-[27px] top-1.5 h-2.5 w-2.5 rounded-full bg-gray-400" />
                Status saat ini: <b>{statusMeta[o.status].label}</b>
              </li>
            </ol>
          </section>
        </div>

        <div className="space-y-6">
          <section className="vs-card space-y-3 p-6">
            <h2 className="font-bold">Pembayaran</h2>
            {payments.length === 0 ? <p className="text-sm text-gray-500">Belum ada pembayaran.</p> : (
              <ul className="space-y-2 text-sm">
                {payments.map((p) => (
                  <li key={p.id} className="flex items-center justify-between gap-2">
                    <span>{p.method} · {idr(p.amount)}</span>
                    <Pill tone={payTone[p.status]}>{payLabel[p.status]}</Pill>
                  </li>
                ))}
              </ul>
            )}
            {waiting && (
              <button disabled={busy} onClick={() => run(() => api.payments.confirm(waiting.id), "Pembayaran dikonfirmasi, pesanan masuk status Diproses")} className={`${btn.ghost} w-full`}>
                Konfirmasi Pembayaran
              </button>
            )}
          </section>
          <section className="vs-card space-y-3 p-6">
            <h2 className="font-bold">Aksi Pesanan</h2>
            {o.status === "sending" ? (
              <button disabled={busy} onClick={() => run(() => api.admin.completeOrder(o.id), "Pesanan diselesaikan, progres misi pembeli diperbarui")} className={`${btn.primary} w-full`}>
                {busy ? "Memproses..." : "Selesaikan Pesanan (item terkirim)"}
              </button>
            ) : (
              <p className="text-xs text-gray-500">Pesanan bisa diselesaikan setelah pembayaran dikonfirmasi (status Diproses).</p>
            )}
            <Link href={`/status/${o.id}`} className={`${btn.ghost} block w-full text-center`}>Lihat Status seperti Pelanggan</Link>
          </section>
        </div>
      </div>
    </div>
  );
}
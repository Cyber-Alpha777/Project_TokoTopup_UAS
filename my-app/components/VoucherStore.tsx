"use client";

import { useState } from "react";
import Link from "next/link";
import "./transaksi.css"; // CSS eksternal
import { fmtDay, idr } from "@/lib/games";
import { ApiError, api, type Offer, type Voucher } from "@/lib/api";
import { refreshPoints, useSession } from "@/lib/session";
import { useFetch } from "@/lib/useFetch";

const offerRule = (o: Pick<Offer, "percent" | "value" | "max_discount" | "min_amount">) =>
  `${o.percent > 0 ? `Diskon ${o.percent}% (maks. ${idr(o.max_discount)})` : `Potongan ${idr(o.value)}`} · Min. top up ${idr(o.min_amount)}`;
const voucherRule = (v: Voucher) =>
  `${v.percent > 0 ? `Diskon ${v.percent}% (maks. ${idr(v.max_discount)})` : `Potongan ${idr(v.discount)}`} · Min. top up ${idr(v.min_amount)}`;

const errText: Record<string, string> = {
  insufficient_points: "Poin tidak cukup untuk menukar penawaran ini.",
  offer_out_of_stock: "Stok penawaran ini sudah habis.",
  offer_inactive: "Penawaran ini sudah tidak aktif.",
};

/** Halaman Misi, poin, dan voucher (poin hanya didapat dari misi yang diselesaikan). */
export default function VoucherStore() {
  const { user, points, loading: sessionLoading } = useSession();
  const isMember = user?.role === "member";
  const quests = useFetch("quests", () => api.rewards.quests(), isMember);
  const progress = useFetch("progress", () => api.rewards.progress(), isMember);
  const offers = useFetch("offers", () => api.rewards.offers(), isMember);
  const mine = useFetch("mine", () => api.rewards.myVouchers(), isMember);

  const [confirm, setConfirm] = useState<Offer | null>(null);
  const [busy, setBusy] = useState(false);
  const [msg, setMsg] = useState<{ type: "ok" | "err"; text: string } | null>(null);

  if (sessionLoading) return <p className="text-center text-gray-500">Memuat...</p>;
  if (!isMember) {
    return (
      <div className="vs-card mx-auto max-w-md p-8 text-center">
        <p className="text-lg font-bold">Halaman khusus Member</p>
        <p className="mt-1 text-sm text-gray-500">Masuk dengan akun Member untuk melihat misi, saldo poin, dan menukar voucher.</p>
        <Link href="/login" className="mt-4 inline-block rounded-lg bg-indigo-600 px-5 py-2 text-sm font-semibold text-white">Masuk</Link>
      </div>
    );
  }

  const claim = (o: Offer) => {
    setMsg(null);
    if (points < o.cost) setMsg({ type: "err", text: `Poin tidak cukup. Kamu butuh ${o.cost - points} Pt lagi untuk ${o.label}.` });
    else setConfirm(o);
  };

  const doExchange = async () => {
    if (!confirm) return;
    setBusy(true);
    try {
      const { voucher } = await api.rewards.exchange(confirm.id);
      setMsg({ type: "ok", text: `Berhasil! ${confirm.label} masuk ke akunmu dengan kode ${voucher.code}. Poin berkurang ${confirm.cost} Pt.` });
      await refreshPoints();
      offers.reload();
      mine.reload();
    } catch (e) {
      setMsg({ type: "err", text: e instanceof ApiError ? errText[e.code] ?? e.message : "Gagal menukar poin." });
    }
    setBusy(false);
    setConfirm(null);
  };

  const prog = new Map((progress.data ?? []).map((p) => [p.quest_id, p]));

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-3xl font-extrabold">Misi &amp; Voucher</h1>
          <p className="mt-1 text-sm text-gray-500">Selesaikan misi untuk dapat poin, lalu tukar dengan voucher diskon.</p>
        </div>
        <p className="rounded-full bg-indigo-50 px-4 py-2 text-sm font-bold text-indigo-700 dark:bg-indigo-900/40 dark:text-indigo-200">
          Saldo poin: {points} Pt
        </p>
      </div>

      {msg && (
        <p role="status" className={`rounded-lg px-4 py-3 text-sm ${msg.type === "ok" ? "bg-green-50 text-green-700 dark:bg-green-900/30 dark:text-green-300" : "bg-red-50 text-red-700 dark:bg-red-900/30 dark:text-red-300"}`}>
          {msg.text}
        </p>
      )}

      <section>
        <h2 className="mb-3 text-xl font-bold">Misi</h2>
        {quests.loading ? <p className="text-sm text-gray-500">Memuat misi...</p> : (quests.data ?? []).length === 0 ? (
          <p className="text-sm text-gray-500">Belum ada misi aktif.</p>
        ) : (
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {(quests.data ?? []).map((q) => {
              const p = prog.get(q.id);
              const cur = Math.min(p?.current ?? 0, q.target);
              return (
                <div key={q.id} className="vs-card p-4">
                  <div className="flex items-start justify-between gap-2">
                    <p className="font-bold">{q.label}</p>
                    <span className="shrink-0 rounded-full bg-indigo-50 px-2 py-0.5 text-xs font-bold text-indigo-700 dark:bg-indigo-900/40 dark:text-indigo-200">+{q.points} Pt</span>
                  </div>
                  <div className="mt-3 h-2 overflow-hidden rounded-full bg-gray-200 dark:bg-gray-700" role="progressbar" aria-valuenow={cur} aria-valuemin={0} aria-valuemax={q.target}>
                    {/* CSS INLINE: lebar bar mengikuti progres */}
                    <div className="h-full rounded-full bg-indigo-600" style={{ width: `${(cur / q.target) * 100}%` }} />
                  </div>
                  <p className="mt-1 text-xs text-gray-500">
                    {p?.completed ? "Selesai, poin sudah masuk" : `${cur} / ${q.target} pesanan selesai`} · s.d. {fmtDay(q.expires_at.slice(0, 10))}
                  </p>
                </div>
              );
            })}
          </div>
        )}
        <p className="mt-2 text-xs text-gray-500">Pesanan dihitung setelah statusnya Berhasil (item sudah dikirim).</p>
      </section>

      <section>
        <h2 className="mb-3 text-xl font-bold">Tukar poin</h2>
        {offers.loading ? <p className="text-sm text-gray-500">Memuat penawaran...</p> : (offers.data ?? []).length === 0 ? (
          <p className="text-sm text-gray-500">Belum ada voucher yang bisa ditukar.</p>
        ) : (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {(offers.data ?? []).map((o) => {
              const enough = points >= o.cost;
              return (
                <div key={o.id} className="vs-card flex items-center gap-4 p-4">
                  <span className="flex h-14 w-14 shrink-0 items-center justify-center rounded-lg bg-indigo-100 text-xl font-bold text-indigo-700 dark:bg-indigo-900/50 dark:text-indigo-200">%</span>
                  <div className="min-w-0 flex-1">
                    <p className="font-bold">{o.label}</p>
                    <p className="text-xs text-gray-500">{offerRule(o)}</p>
                    <p className="text-[11px] text-gray-400">Sisa stok {o.stock}</p>
                    <p className="mt-1 text-sm font-bold text-indigo-600">{o.cost} Pt</p>
                  </div>
                  <button onClick={() => claim(o)} className={`rounded-lg px-4 py-2 text-sm font-semibold ${enough ? "bg-indigo-600 text-white hover:bg-indigo-700" : "bg-gray-200 text-gray-500 dark:bg-gray-700"}`}>
                    Tukar
                  </button>
                </div>
              );
            })}
          </div>
        )}
      </section>

      <section>
        <h2 className="mb-3 text-xl font-bold">Voucher milikmu ({(mine.data ?? []).length})</h2>
        {(mine.data ?? []).length === 0 ? (
          <p className="text-sm text-gray-500">Belum ada voucher. Tukar poin di atas, lalu pakai saat top up.</p>
        ) : (
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {(mine.data ?? []).map((v) => (
              <div key={v.id} className="vs-card p-4">
                <p className="font-bold">{v.percent > 0 ? `Diskon ${v.percent}%` : `Potongan ${idr(v.discount)}`}</p>
                <p className="text-xs text-gray-500">{voucherRule(v)}</p>
                <p className="mt-1 font-mono text-xs text-gray-400">Kode {v.code}</p>
                <p className="text-[11px] text-gray-400">Berlaku s.d. {fmtDay(v.expires_at.slice(0, 10))}</p>
              </div>
            ))}
          </div>
        )}
      </section>

      {confirm && (
        <div className="fixed inset-0 z-30 flex items-center justify-center bg-black/50 p-4" role="dialog" aria-modal="true">
          <div className="vs-card w-full max-w-sm p-6 text-center">
            <p className="text-lg font-bold">Konfirmasi penukaran</p>
            <p className="mt-2 text-sm text-gray-500">Tukar {confirm.cost} Pt dengan {confirm.label}?</p>
            <div className="mt-5 flex gap-2">
              <button onClick={() => setConfirm(null)} disabled={busy} className="flex-1 rounded-lg border border-gray-300 py-2 text-sm font-semibold dark:border-gray-600">Batal</button>
              <button onClick={doExchange} disabled={busy} className="flex-1 rounded-lg bg-indigo-600 py-2 text-sm font-semibold text-white hover:bg-indigo-700 disabled:opacity-60">{busy ? "Memproses..." : "Tukar"}</button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
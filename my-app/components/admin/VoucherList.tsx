"use client";

import { useState } from "react";
import Link from "next/link";
import { fmtDay, idr } from "@/lib/games";
import { api, type Offer, type Voucher } from "@/lib/api";
import { useNow } from "@/lib/store";
import { useFetch } from "@/lib/useFetch";
import { ErrorBox, Loading } from "./state";
import { ErrorBanner, Modal, PageHeader, Pagination, Pill, Toast, btn, takeFlash } from "./ui";

const PAGE = 10;
const rule = (x: { percent: number; value?: number; discount?: number; max_discount: number; min_amount: number }) =>
  `${x.percent > 0 ? `Diskon ${x.percent}% (maks. ${idr(x.max_discount)})` : `Potongan ${idr(x.value ?? x.discount ?? 0)}`} · min. ${idr(x.min_amount)}`;

const offerState = (o: Offer) => (!o.active ? "Nonaktif" : o.stock <= 0 ? "Habis" : "Aktif");
const offerTone = { Aktif: "green", Habis: "yellow", Nonaktif: "gray" } as const;

export default function VoucherList() {
  const now = useNow();
  const [tab, setTab] = useState<"offers" | "vouchers">("offers");
  const [page, setPage] = useState(1);
  const [off, setOff] = useState<Offer | null>(null);
  const [busy, setBusy] = useState(false);
  const [toast, setToast] = useState<string | null>(takeFlash);
  const [err, setErr] = useState("");

  const offers = useFetch("admin-offers", () => api.admin.offers(), tab === "offers");
  const vouchers = useFetch(`admin-vouchers-${page}`, () => api.admin.vouchers({ page, page_size: PAGE }), tab === "vouchers");

  const deactivate = async (o: Offer) => {
    setBusy(true);
    setErr("");
    try {
      await api.admin.deactivateOffer(o.id);
      setToast(`Voucher ${o.label} dinonaktifkan`);
      offers.reload();
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Gagal menonaktifkan voucher.");
    }
    setBusy(false);
    setOff(null);
  };

  const voucherState = (v: Voucher) => {
    if (!v.active) return "Nonaktif";
    if (now > 0 && new Date(v.expires_at).getTime() < now) return "Berakhir";
    if (v.quota <= 0) return "Terpakai";
    return "Aktif";
  };
  const vTone = { Aktif: "green", Terpakai: "gray", Berakhir: "gray", Nonaktif: "red" } as const;

  const total = vouchers.data?.total ?? 0;

  return (
    <div>
      <PageHeader title="Kelola Voucher" sub="Voucher tukar poin untuk Member dan voucher yang sudah terbit"
        right={<Link href="/admin/voucher/baru" className={btn.primary}>+ Tambah Voucher</Link>} />
      <Toast message={toast} onClose={() => setToast(null)} />
      {err && <ErrorBanner>{err}</ErrorBanner>}

      <div className="mb-4 flex gap-2">
        {([["offers", "Voucher Tukar Poin"], ["vouchers", "Voucher Terbit"]] as const).map(([k, l]) => (
          <button key={k} onClick={() => { setTab(k); setPage(1); }}
            className={`rounded-full border px-4 py-1.5 text-sm font-semibold transition ${tab === k ? "border-gray-900 bg-gray-900 text-white dark:border-white dark:bg-white dark:text-gray-900" : "border-gray-300 hover:border-indigo-500 dark:border-gray-600"}`}>
            {l}
          </button>
        ))}
      </div>

      {tab === "offers" ? (
        offers.loading ? <Loading /> : offers.error ? <ErrorBox error={offers.error} onRetry={offers.reload} /> : (
          <>
            <p className="mb-3 text-xs text-gray-500">Member menukar poin dengan voucher ini di halaman Voucher, lalu memakainya di checkout. Voucher yang sudah ditukar tetap bisa dipakai walau penawarannya dinonaktifkan.</p>
            <div className="vs-card overflow-hidden">
              <div className="overflow-x-auto">
                <table className="ad-table">
                  <thead><tr><th>Nama Voucher</th><th>Aturan</th><th>Poin Tukar</th><th>Stok</th><th>Status</th><th>Aksi</th></tr></thead>
                  <tbody>
                    {(offers.data ?? []).map((o) => (
                      <tr key={o.id}>
                        <td className="font-semibold">{o.label}</td>
                        <td>{rule(o)}</td>
                        <td>{o.cost} poin</td>
                        <td>{o.stock}</td>
                        <td><Pill tone={offerTone[offerState(o)]}>{offerState(o)}</Pill></td>
                        <td>{o.active ? <button onClick={() => setOff(o)} className="text-sm font-semibold text-red-600 hover:underline">Nonaktifkan</button> : <span className="text-gray-400">-</span>}</td>
                      </tr>
                    ))}
                    {(offers.data ?? []).length === 0 && <tr><td colSpan={6} className="py-10 text-center text-gray-500">Belum ada voucher tukar poin.</td></tr>}
                  </tbody>
                </table>
              </div>
            </div>
          </>
        )
      ) : (
        vouchers.loading ? <Loading /> : vouchers.error ? <ErrorBox error={vouchers.error} onRetry={vouchers.reload} /> : (
          <div className="vs-card overflow-hidden">
            <div className="overflow-x-auto">
              <table className="ad-table">
                <thead><tr><th>Kode</th><th>Aturan</th><th>Pemilik</th><th>Kuota</th><th>Berlaku s.d.</th><th>Status</th></tr></thead>
                <tbody>
                  {(vouchers.data?.data ?? []).map((v) => {
                    const st = voucherState(v);
                    return (
                      <tr key={v.id}>
                        <td className="font-mono font-semibold">{v.code}</td>
                        <td>{rule(v)}</td>
                        <td>{v.owner_id ? `Member #${v.owner_id}` : "Umum"}</td>
                        <td>{v.quota}</td>
                        <td className="whitespace-nowrap">{fmtDay(v.expires_at.slice(0, 10))}</td>
                        <td><Pill tone={vTone[st]}>{st}</Pill></td>
                      </tr>
                    );
                  })}
                  {(vouchers.data?.data ?? []).length === 0 && <tr><td colSpan={6} className="py-10 text-center text-gray-500">Belum ada voucher yang terbit.</td></tr>}
                </tbody>
              </table>
            </div>
            <Pagination p={{ page, setPage, pages: Math.max(1, Math.ceil(total / PAGE)), slice: [], from: total ? (page - 1) * PAGE + 1 : 0, to: Math.min(page * PAGE, total) }} total={total} noun="voucher" />
          </div>
        )
      )}

      {off && (
        <Modal title="Nonaktifkan Voucher?" onClose={() => setOff(null)}
          footer={<><button onClick={() => setOff(null)} className={btn.ghost}>Batal</button>
            <button disabled={busy} onClick={() => deactivate(off)} className={btn.danger}>Ya, Nonaktifkan</button></>}>
          <p className="text-sm text-gray-600 dark:text-gray-300">Voucher {off.label} tidak bisa lagi ditukar Member dan tidak bisa diaktifkan kembali. Voucher yang sudah ditukar tetap bisa dipakai sampai masa berlaku habis.</p>
        </Modal>
      )}
    </div>
  );
}
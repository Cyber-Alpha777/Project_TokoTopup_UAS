"use client";

import { useState } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { idr } from "@/lib/games";
import { api, type OrderStatus } from "@/lib/api";
import { useFetch } from "@/lib/useFetch";
import { statusMeta } from "./Dashboard";
import { ErrorBox, Loading } from "./state";
import { ErrorBanner, PageHeader, Pagination, Pill, Toast, btn } from "./ui";

const PAGE = 10;
const tabs: [OrderStatus | "", string][] = [["", "Semua"], ["pending", "Pending"], ["sending", "Diproses"], ["completed", "Berhasil"], ["cancelled", "Dibatalkan"]];

export default function PesananList() {
  const sp = useSearchParams().get("status");
  const [status, setStatus] = useState<OrderStatus | "">(tabs.some(([k]) => k === sp) ? (sp as OrderStatus) : "");
  const [page, setPage] = useState(1);
  const [busyId, setBusyId] = useState<number | null>(null);
  const [toast, setToast] = useState<string | null>(null);
  const [err, setErr] = useState("");

  const res = useFetch(`admin-orders-${status}-${page}`, () => api.admin.orders({ status: status || undefined, page, page_size: PAGE }));
  const list = res.data?.data ?? [];
  const total = res.data?.total ?? 0;
  const pages = Math.max(1, Math.ceil(total / PAGE));

  const pick = (s: OrderStatus | "") => { setStatus(s); setPage(1); };
  const complete = async (id: number) => {
    setBusyId(id);
    setErr("");
    try {
      await api.admin.completeOrder(id);
      setToast(`Pesanan #${id} diselesaikan, progres misi pembeli diperbarui`);
      res.reload();
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Gagal menyelesaikan pesanan.");
    }
    setBusyId(null);
  };

  return (
    <div>
      <PageHeader title="Kelola Pesanan" sub="Transaksi pelanggan; selesaikan pesanan yang sudah dibayar" />
      <Toast message={toast} onClose={() => setToast(null)} />
      {err && <ErrorBanner>{err}</ErrorBanner>}

      <div className="mb-4 flex flex-wrap gap-2">
        {tabs.map(([k, l]) => (
          <button key={k || "all"} onClick={() => pick(k)}
            className={`rounded-full border px-4 py-1.5 text-sm font-semibold transition ${status === k ? "border-gray-900 bg-gray-900 text-white dark:border-white dark:bg-white dark:text-gray-900" : "border-gray-300 hover:border-indigo-500 dark:border-gray-600"}`}>
            {l}
          </button>
        ))}
      </div>

      {res.loading ? <Loading /> : res.error ? <ErrorBox error={res.error} onRetry={res.reload} /> : list.length === 0 ? (
        <div className="vs-card p-14 text-center">
          <p className="text-4xl">🔍</p>
          <p className="mt-3 text-lg font-bold">Pesanan tidak ditemukan</p>
          <p className="mt-1 text-sm text-gray-500">{status ? "Tidak ada pesanan dengan status ini." : "Belum ada pesanan masuk."}</p>
          {status && <button onClick={() => pick("")} className={`${btn.dark} mt-5`}>Reset Filter</button>}
        </div>
      ) : (
        <div className="vs-card overflow-hidden">
          <div className="overflow-x-auto">
            <table className="ad-table">
              <thead><tr><th>No. Order</th><th>Game &amp; Produk</th><th>Pelanggan</th><th>Total</th><th>Status</th><th>Aksi</th></tr></thead>
              <tbody>
                {list.map((o) => (
                  <tr key={o.id}>
                    <td className="font-semibold">#{o.id}</td>
                    <td>{(o.game_name ?? "-").split(":")[0]} - {o.product_label ?? "-"}</td>
                    <td>{o.buyer_name} - {o.buyer_email}</td>
                    <td className="font-semibold">{idr(o.price)}</td>
                    <td><Pill tone={statusMeta[o.status].tone}>{statusMeta[o.status].label}</Pill></td>
                    <td className="whitespace-nowrap">
                      <Link href={`/admin/pesanan/${o.id}`} className={btn.link}>Detail</Link>
                      {o.status === "sending" && (
                        <>
                          <span className="mx-2 text-gray-300">|</span>
                          <button onClick={() => complete(o.id)} disabled={busyId === o.id} className="text-sm font-semibold text-green-600 hover:underline disabled:opacity-50">
                            {busyId === o.id ? "Memproses..." : "Selesaikan"}
                          </button>
                        </>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <Pagination p={{ page, setPage, pages, slice: [], from: (page - 1) * PAGE + 1, to: Math.min(page * PAGE, total) }} total={total} noun="pesanan" />
        </div>
      )}
    </div>
  );
}
"use client";

import { useState } from "react";
import Link from "next/link";
import { idr } from "@/lib/games";
import { api, type Product } from "@/lib/api";
import { useFetch } from "@/lib/useFetch";
import { ErrorBox, Loading } from "./state";
import { ErrorBanner, Modal, PageHeader, Pagination, Pill, Toast, btn, inputCls, takeFlash, usePaged } from "./ui";

type Mode = "percent" | "nominal";
const NUM = /^[+-]?\d+([.,]\d+)?$/;

export default function ProdukList() {
  const res = useFetch("admin-catalog", () => Promise.all([api.admin.games(), api.admin.products()]));
  const games = res.data?.[0] ?? [];
  const products = res.data?.[1] ?? [];
  const gameName = (id: number) => games.find((g) => g.id === id)?.name.split(":")[0] ?? String(id);

  const [q, setQ] = useState("");
  const [gameF, setGameF] = useState("");
  const [statusF, setStatusF] = useState("");
  const [selected, setSelected] = useState<number[]>([]);
  const [step, setStep] = useState<null | "form" | "confirm">(null);
  const [mode, setMode] = useState<Mode>("percent");
  const [value, setValue] = useState("");
  const [toast, setToast] = useState<string | null>(takeFlash);
  const [off, setOff] = useState<Product | null>(null);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");

  const list = products.filter((p) =>
    (!gameF || String(p.game_id) === gameF) &&
    (!statusF || (statusF === "on") === p.active) &&
    (gameName(p.game_id) + " " + p.label).toLowerCase().includes(q.trim().toLowerCase())
  );
  const pg = usePaged(list, 8);

  const chosen = products.filter((p) => selected.includes(p.id));
  const num = Number(value.replace(",", "."));
  const formatOk = NUM.test(value.trim()) && num !== 0;
  const preview = chosen.map((p) => ({ p, next: Math.round(mode === "percent" ? p.price * (1 + num / 100) : p.price + num) }));
  const valid = formatOk && preview.every((x) => x.next > 0);
  const showError = value.trim() !== "" && !valid;

  const toggle = (id: number) => setSelected((cur) => (cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id]));
  const allOnPage = pg.slice.length > 0 && pg.slice.every((p) => selected.includes(p.id));
  const toggleAll = () => setSelected((cur) => allOnPage ? cur.filter((id) => !pg.slice.some((p) => p.id === id)) : [...new Set([...cur, ...pg.slice.map((p) => p.id)])]);

  const setActive = async (p: Product, active: boolean) => {
    setBusy(true);
    setErr("");
    try {
      await api.admin.setProductActive(p.id, active);
      setToast(`Produk ${gameName(p.game_id)} ${p.label} ${active ? "diaktifkan" : "dinonaktifkan"}`);
      res.reload();
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Gagal mengubah status produk.");
    }
    setBusy(false);
    setOff(null);
  };

  const save = async () => {
    setBusy(true);
    setErr("");
    let done = 0;
    try {
      for (const x of preview) { await api.admin.updatePrice(x.p.id, x.next); done++; }
      setToast(`Harga ${done} produk berhasil diperbarui`);
      setSelected([]);
      setValue("");
    } catch (e) {
      setErr(`${e instanceof Error ? e.message : "Gagal memperbarui harga."} (${done} dari ${preview.length} produk sudah diperbarui)`);
    }
    res.reload();
    setBusy(false);
    setStep(null);
  };
  const close = () => setStep(null);

  const names = chosen.slice(0, 3).map((p) => `${gameName(p.game_id)} ${p.label}`).join(", ") + (chosen.length > 3 ? ` +${chosen.length - 3} lainnya` : "");
  const sign = num > 0 ? "+" : "";

  return (
    <div>
      <PageHeader title="Kelola Produk" sub="Daftar produk dan harga jual"
        right={<button disabled={selected.length === 0} onClick={() => setStep("form")} className={btn.dark}>Ubah Harga Massal</button>} />
      <Toast message={toast} onClose={() => setToast(null)} />
      {err && <ErrorBanner>{err}</ErrorBanner>}

      <div className="mb-4 flex flex-wrap items-center gap-3">
        <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Cari game atau nominal..." className={`${inputCls()} max-w-xs`} />
        <select value={gameF} onChange={(e) => setGameF(e.target.value)} className={`${inputCls()} w-auto`} aria-label="Filter game">
          <option value="">Semua Game</option>
          {games.map((g) => <option key={g.id} value={g.id}>{g.name}</option>)}
        </select>
        <select value={statusF} onChange={(e) => setStatusF(e.target.value)} className={`${inputCls()} w-auto`} aria-label="Filter status">
          <option value="">Semua Status</option><option value="on">Aktif</option><option value="off">Nonaktif</option>
        </select>
        <Link href="/admin/produk/baru" className={`${btn.primary} ml-auto`}>+ Tambah Produk</Link>
      </div>

      {selected.length > 0 ? (
        <p className="mb-3 flex items-center gap-3 rounded-lg bg-indigo-50 px-4 py-2 text-sm font-semibold text-indigo-700 dark:bg-indigo-900/30 dark:text-indigo-200">
          {selected.length} produk dipilih
          <button onClick={() => setSelected([])} className="font-semibold underline">Batal pilih</button>
        </p>
      ) : <p className="mb-3 text-xs text-gray-500">Centang produk untuk mengubah harga secara massal</p>}

      {res.loading ? <Loading /> : res.error ? <ErrorBox error={res.error} onRetry={res.reload} /> : (
        <div className="vs-card overflow-hidden">
          <div className="overflow-x-auto">
            <table className="ad-table">
              <thead>
                <tr>
                  <th className="w-8"><input type="checkbox" checked={allOnPage} onChange={toggleAll} aria-label="Pilih semua" /></th>
                  <th>Game</th><th>Produk / Nominal</th><th>Kategori</th><th>Harga Jual</th><th>Harga Coret</th><th>Status</th><th>Aksi</th>
                </tr>
              </thead>
              <tbody>
                {pg.slice.map((p) => (
                  <tr key={p.id} data-selected={selected.includes(p.id)}>
                    <td><input type="checkbox" checked={selected.includes(p.id)} onChange={() => toggle(p.id)} aria-label={`Pilih ${p.label}`} /></td>
                    <td>{gameName(p.game_id)}</td>
                    <td className="font-semibold">{p.label}</td>
                    <td>{p.category}</td>
                    <td className="font-semibold">{idr(p.price)}</td>
                    <td>{p.old_price > 0 ? idr(p.old_price) : "-"}</td>
                    <td><Pill tone={p.active ? "green" : "gray"}>{p.active ? "Aktif" : "Nonaktif"}</Pill></td>
                    <td className="whitespace-nowrap">
                      <Link href={`/admin/produk/${p.id}`} className={btn.link}>Edit</Link>
                      <span className="mx-2 text-gray-300">|</span>
                      {p.active
                        ? <button onClick={() => setOff(p)} className="text-sm font-semibold text-red-600 hover:underline">Nonaktifkan</button>
                        : <button disabled={busy} onClick={() => setActive(p, true)} className={btn.link}>Aktifkan</button>}
                    </td>
                  </tr>
                ))}
                {pg.slice.length === 0 && <tr><td colSpan={8} className="py-10 text-center text-gray-500">Tidak ada produk yang cocok.</td></tr>}
              </tbody>
            </table>
          </div>
          <Pagination p={pg} total={list.length} noun="produk" />
        </div>
      )}

      {off && (
        <Modal title="Nonaktifkan Produk?" onClose={() => setOff(null)}
          footer={<><button onClick={() => setOff(null)} className={btn.ghost}>Batal</button>
            <button disabled={busy} onClick={() => setActive(off, false)} className={btn.danger}>Ya, Nonaktifkan</button></>}>
          <p className="text-sm text-gray-600 dark:text-gray-300">Produk {gameName(off.game_id)} {off.label} tidak tampil lagi di Katalog. Pesanan yang masih menunggu pembayaran untuk produk ini otomatis dibatalkan. Kamu bisa mengaktifkannya lagi kapan saja.</p>
        </Modal>
      )}

      {step === "form" && (
        <Modal wide title="Ubah Harga Massal" onClose={close}
          footer={<><button onClick={close} className={btn.ghost}>Batal</button><button disabled={!valid} onClick={() => setStep("confirm")} className={btn.primary}>Lanjut ke Konfirmasi</button></>}>
          <p className="mb-4 rounded-lg bg-gray-100 px-3 py-2 text-sm dark:bg-gray-700/50">{chosen.length} produk dipilih: {names}</p>
          {showError && (
            <div role="alert" className="mb-4 rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700 dark:bg-red-900/30 dark:text-red-300">
              <p className="font-semibold">! Nilai harga tidak valid</p>
              <p className="text-xs">Masukkan angka saja, contoh +5 atau -3. Harga baru tidak boleh nol atau negatif.</p>
            </div>
          )}
          <p className="mb-1 text-xs font-semibold">Jenis perubahan</p>
          <div className="mb-4 flex gap-2">
            {([["percent", "Persentase (%)"], ["nominal", "Nominal (IDR)"]] as const).map(([k, l]) => (
              <button key={k} onClick={() => setMode(k)} className={`rounded-lg border px-4 py-2 text-sm font-semibold ${mode === k ? "border-indigo-600 bg-indigo-600 text-white" : "border-gray-300 dark:border-gray-600"}`}>{l}</button>
            ))}
          </div>
          <label className="block text-xs font-semibold">
            Nilai perubahan
            <div className="relative mt-1">
              <input value={value} onChange={(e) => setValue(e.target.value)} placeholder={mode === "percent" ? "+5" : "+1000"} className={`${inputCls(showError)} pr-10`} inputMode="text" />
              <span className="absolute right-3 top-1/2 -translate-y-1/2 text-sm text-gray-500">{mode === "percent" ? "%" : "IDR"}</span>
            </div>
            <span className="mt-1 block font-normal text-gray-500">Angka positif untuk menaikkan, negatif untuk menurunkan harga. Contoh: +5 atau -3.</span>
          </label>
          {valid && (
            <div className="mt-4">
              <p className="mb-1 text-xs font-semibold">Pratinjau harga</p>
              <table className="ad-table"><thead><tr><th>Produk</th><th>Harga Lama</th><th>Harga Baru</th></tr></thead>
                <tbody>{preview.map(({ p, next }) => <tr key={p.id}><td>{gameName(p.game_id)} {p.label}</td><td>{idr(p.price)}</td><td className="font-bold">{idr(next)}</td></tr>)}</tbody></table>
            </div>
          )}
        </Modal>
      )}

      {step === "confirm" && (
        <Modal wide title="Konfirmasi Perubahan Harga" onClose={close}
          footer={<><button onClick={() => setStep("form")} className={btn.ghost}>Kembali</button><button disabled={busy} onClick={save} className={btn.primary}>{busy ? "Menyimpan..." : "Konfirmasi & Simpan"}</button></>}>
          <table className="ad-table"><thead><tr><th>Produk</th><th>Harga Lama</th><th>Harga Baru</th></tr></thead>
            <tbody>{preview.map(({ p, next }) => <tr key={p.id}><td>{gameName(p.game_id)} {p.label}</td><td>{idr(p.price)}</td><td className="font-bold">{idr(next)}</td></tr>)}</tbody></table>
          <p className="mt-4 rounded-lg bg-yellow-50 px-3 py-2 text-xs text-yellow-800 dark:bg-yellow-900/20 dark:text-yellow-200">! Harga baru langsung berlaku di toko untuk semua pelanggan. Pesanan yang sudah dibuat memakai harga lama.</p>
          <p className="mt-3 text-xs text-gray-500">Ringkasan: {mode === "percent" ? "Persentase (%)" : "Nominal (IDR)"} | Nilai {sign}{num}{mode === "percent" ? "%" : " IDR"} | {chosen.length} produk</p>
        </Modal>
      )}
    </div>
  );
}
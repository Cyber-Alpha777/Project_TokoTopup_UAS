"use client";

import { useState } from "react";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { ApiError, api, type Game, type Product } from "@/lib/api";
import { useFetch } from "@/lib/useFetch";
import { ErrorBox, Loading } from "./state";
import { ErrorBanner, Field, PageHeader, Pill, btn, inputCls, setFlash } from "./ui";

/** Form yang sama untuk Tambah & Edit Produk (id dari URL; "baru" = tambah) */
export default function ProdukForm() {
  const { id } = useParams<{ id?: string }>();
  const res = useFetch("admin-catalog", () => Promise.all([api.admin.games(), api.admin.products()]));

  if (res.loading) return <Loading />;
  if (res.error || !res.data) return <ErrorBox error={res.error ?? new Error("Data tidak tersedia")} onRetry={res.reload} />;
  const [games, products] = res.data;
  const existing = id ? products.find((p) => String(p.id) === id) : undefined;
  if (id && !existing) {
    return (
      <div className="vs-card max-w-md p-8 text-center">
        <p className="font-bold">Produk tidak ditemukan</p>
        <Link href="/admin/produk" className={`${btn.primary} mt-4 inline-block`}>Kembali ke Kelola Produk</Link>
      </div>
    );
  }
  return <Inner key={existing?.id ?? "baru"} existing={existing} games={games} products={products} />;
}

function Inner({ existing, games, products }: { existing?: Product; games: Game[]; products: Product[] }) {
  const router = useRouter();
  const [f, setF] = useState({
    gameId: existing ? String(existing.game_id) : "", label: existing?.label ?? "", category: existing?.category ?? "",
    price: existing ? String(existing.price) : "", oldPrice: existing && existing.old_price > 0 ? String(existing.old_price) : "",
  });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [serverErr, setServerErr] = useState("");
  const [busy, setBusy] = useState(false);
  const set = (k: string, v: string) => setF((p) => ({ ...p, [k]: v }));
  const digits = (k: string) => (e: React.ChangeEvent<HTMLInputElement>) => set(k, e.target.value.replace(/\D/g, ""));

  const categories = [...new Set(products.filter((p) => String(p.game_id) === f.gameId).map((p) => p.category))];

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    const er: Record<string, string> = {};
    const price = Number(f.price);
    const oldPrice = f.oldPrice ? Number(f.oldPrice) : 0;
    if (!f.gameId) er.gameId = "Game wajib dipilih";
    if (f.label.trim().length < 2) er.label = "Nama produk wajib diisi";
    else if (products.some((p) => String(p.game_id) === f.gameId && p.id !== existing?.id && p.label.toLowerCase() === f.label.trim().toLowerCase())) er.label = "Produk dengan nama ini sudah ada di game tersebut";
    if (!(Number.isInteger(price) && price > 0)) er.price = "Harga jual harus berupa angka lebih dari 0";
    if (oldPrice && oldPrice <= price) er.oldPrice = "Harga coret harus lebih besar dari harga jual (kosongkan jika tidak ada)";
    setErrors(er);
    setServerErr("");
    if (Object.keys(er).length) return;

    setBusy(true);
    try {
      const category = f.category.trim() || "Top Up";
      if (existing) {
        await api.admin.updateProduct(existing.id, { label: f.label.trim(), category, price, old_price: oldPrice || undefined });
      } else {
        await api.admin.addProduct(Number(f.gameId), { label: f.label.trim(), price, category, old_price: oldPrice || undefined });
      }
      setFlash(`Produk ${f.label.trim()} berhasil disimpan`);
      router.push("/admin/produk");
    } catch (err) {
      if (err instanceof ApiError && err.fields) {
        setErrors({ label: err.fields.label, price: err.fields.price, category: err.fields.category, oldPrice: err.fields.old_price });
      } else {
        setServerErr(err instanceof Error ? err.message : "Gagal menyimpan produk.");
      }
      setBusy(false);
    }
  };

  return (
    <div>
      <Link href="/admin/produk" className={btn.link}>← Kembali ke Kelola Produk</Link>
      <div className="mt-3"><PageHeader title={existing ? "Edit Produk" : "Tambah Produk"} sub="Form yang sama dipakai untuk Edit; kolom terisi otomatis dari produk terpilih" /></div>
      {(Object.values(errors).some(Boolean) || serverErr) && <ErrorBanner>{serverErr || "Periksa kembali isian yang ditandai"}</ErrorBanner>}

      <form onSubmit={submit} noValidate className="grid gap-6 lg:grid-cols-[1fr_300px]">
        <div className="vs-card space-y-5 p-6">
          <Field label="Game" hint={existing ? "Game tidak bisa diubah setelah produk dibuat" : undefined} error={errors.gameId}>
            <select value={f.gameId} disabled={!!existing} onChange={(e) => set("gameId", e.target.value)} className={inputCls(!!errors.gameId)}>
              <option value="">Pilih game</option>
              {games.filter((g) => g.active || g.id === existing?.game_id).map((g) => <option key={g.id} value={g.id}>{g.name}</option>)}
            </select>
          </Field>
          <Field label="Nama produk / nominal" error={errors.label}>
            <input value={f.label} onChange={(e) => set("label", e.target.value)} placeholder="Contoh: 86 Diamonds" className={inputCls(!!errors.label)} />
          </Field>
          <Field label="Kategori" hint="Pengelompokan tab di halaman top up, contoh: Diamonds, Weekly Pass. Kosong = Top Up" error={errors.category}>
            <input value={f.category} onChange={(e) => set("category", e.target.value)} list="kategori-produk" placeholder="Diamonds" className={inputCls(!!errors.category)} />
            <datalist id="kategori-produk">{categories.map((c) => <option key={c} value={c} />)}</datalist>
          </Field>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Harga jual" hint="Harga yang tampil di Katalog" error={errors.price}>
              <input value={f.price} onChange={digits("price")} placeholder="IDR 0" inputMode="numeric" className={inputCls(!!errors.price)} />
            </Field>
            <Field label="Harga coret (opsional)" hint="Jika diisi, produk tampil di Tawaran Spesial" error={errors.oldPrice}>
              <input value={f.oldPrice} onChange={digits("oldPrice")} placeholder="IDR 0" inputMode="numeric" className={inputCls(!!errors.oldPrice)} />
            </Field>
          </div>
          {existing && (
            <div>
              <p className="mb-2 text-xs font-semibold">Status produk</p>
              <Pill tone={existing.active ? "green" : "gray"}>{existing.active ? "Aktif" : "Nonaktif"}</Pill>
              <p className="mt-1 text-xs text-gray-500">Ubah status lewat tombol Aktifkan / Nonaktifkan di daftar produk.</p>
            </div>
          )}
          <div className="flex justify-end gap-2 border-t border-gray-100 pt-4 dark:border-gray-700">
            <Link href="/admin/produk" className={btn.ghost}>Batal</Link>
            <button disabled={busy} className={btn.primary}>{busy ? "Menyimpan..." : "Simpan Produk"}</button>
          </div>
        </div>

        <aside className="vs-card h-fit p-5 text-sm">
          <h2 className="font-bold">Panduan harga</h2>
          <ul className="mt-3 list-disc space-y-3 pl-5 text-gray-600 dark:text-gray-400">
            <li>Produk baru langsung berstatus Aktif dan tampil di Katalog.</li>
            <li>Produk nonaktif tidak tampil di Katalog dan tidak bisa dipesan.</li>
            <li>Untuk menaikkan banyak harga sekaligus, gunakan Ubah Harga Massal di daftar produk.</li>
          </ul>
        </aside>
      </form>
    </div>
  );
}
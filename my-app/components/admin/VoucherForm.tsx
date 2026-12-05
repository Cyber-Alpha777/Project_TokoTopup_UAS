"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { idr } from "@/lib/games";
import { ApiError, api } from "@/lib/api";
import { ErrorBanner, Field, PageHeader, btn, inputCls, setFlash } from "./ui";

/** Tambah voucher tukar poin (penawaran): potongan persen atau nominal. */
export default function VoucherForm() {
  const router = useRouter();
  const [f, setF] = useState({ label: "", kind: "percent" as "percent" | "nominal", value: "", maxDiscount: "", minAmount: "0", cost: "", stock: "100" });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [serverErr, setServerErr] = useState("");
  const [busy, setBusy] = useState(false);
  const set = (k: string, v: string) => setF((p) => ({ ...p, [k]: v }));
  const digits = (k: string) => (e: React.ChangeEvent<HTMLInputElement>) => set(k, e.target.value.replace(/\D/g, ""));
  const isPercent = f.kind === "percent";

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    const er: Record<string, string> = {};
    const value = Number(f.value);
    if (f.label.trim().length < 3) er.label = "Nama voucher wajib diisi (min. 3 karakter)";
    if (isPercent) {
      if (!(value >= 1 && value <= 100)) er.value = "Nilai diskon harus antara 1 dan 100";
      if (!(Number(f.maxDiscount) > 0)) er.maxDiscount = "Maksimal potongan harus lebih dari 0";
    } else if (!(value > 0)) er.value = "Nominal potongan harus lebih dari 0";
    if (f.minAmount === "") er.minAmount = "Minimal pembelian wajib diisi (isi 0 jika tanpa minimal)";
    if (!(Number(f.cost) > 0)) er.cost = "Poin untuk menukar harus lebih dari 0";
    if (!(Number(f.stock) >= 1)) er.stock = "Stok minimal 1";
    setErrors(er);
    setServerErr("");
    if (Object.keys(er).length) return;

    setBusy(true);
    try {
      await api.admin.createOffer({
        label: f.label.trim(), cost: Number(f.cost), stock: Number(f.stock), min_amount: Number(f.minAmount),
        ...(isPercent ? { percent: value, max_discount: Number(f.maxDiscount) } : { value }),
      });
      setFlash(`Voucher ${f.label.trim()} berhasil disimpan`);
      router.push("/admin/voucher");
    } catch (err) {
      if (err instanceof ApiError && err.fields) setErrors({ ...err.fields, maxDiscount: err.fields.max_discount, minAmount: err.fields.min_amount });
      else setServerErr(err instanceof Error ? err.message : "Gagal menyimpan voucher.");
      setBusy(false);
    }
  };

  const title = f.label.trim() || (f.value ? (isPercent ? `Diskon ${f.value}%` : `Potongan ${idr(Number(f.value))}`) : "Nama voucher");

  return (
    <div>
      <Link href="/admin/voucher" className={btn.link}>← Kembali ke Kelola Voucher</Link>
      <div className="mt-3"><PageHeader title="Tambah Voucher" sub="Voucher ditukar Member dengan poin dan dipakai di Checkout" /></div>
      {(Object.values(errors).some(Boolean) || serverErr) && <ErrorBanner>{serverErr || "Periksa kembali isian yang ditandai"}</ErrorBanner>}

      <form onSubmit={submit} noValidate className="grid gap-6 lg:grid-cols-[1fr_300px]">
        <div className="vs-card space-y-5 p-6">
          <Field label="Nama voucher" hint="Tampil di halaman Voucher milik Member" error={errors.label}>
            <input value={f.label} onChange={(e) => set("label", e.target.value)} placeholder="Diskon 20%" className={inputCls(!!errors.label)} />
          </Field>
          <div>
            <p className="mb-1 text-xs font-semibold">Jenis potongan</p>
            <div className="flex gap-2">
              {([["percent", "Persentase (%)"], ["nominal", "Nominal (IDR)"]] as const).map(([k, l]) => (
                <button type="button" key={k} onClick={() => set("kind", k)} className={`rounded-lg border px-4 py-2 text-sm font-semibold ${f.kind === k ? "border-indigo-600 bg-indigo-600 text-white" : "border-gray-300 dark:border-gray-600"}`}>{l}</button>
              ))}
            </div>
          </div>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label={isPercent ? "Nilai diskon" : "Nominal potongan"} hint={isPercent ? "Isi angka 1 - 100" : undefined} error={errors.value}>
              <div className="relative">
                <input value={f.value} onChange={digits("value")} inputMode="numeric" placeholder={isPercent ? "20" : "5000"} className={`${inputCls(!!errors.value)} pr-12`} />
                <span className="absolute right-3 top-1/2 -translate-y-1/2 text-sm text-gray-500">{isPercent ? "%" : "IDR"}</span>
              </div>
            </Field>
            {isPercent && (
              <Field label="Maksimal potongan" hint="Batas potongan untuk voucher persen" error={errors.maxDiscount}>
                <input value={f.maxDiscount} onChange={digits("maxDiscount")} inputMode="numeric" placeholder="IDR 10000" className={inputCls(!!errors.maxDiscount)} />
              </Field>
            )}
            <Field label="Minimal pembelian" error={errors.minAmount}>
              <input value={f.minAmount} onChange={digits("minAmount")} inputMode="numeric" placeholder="IDR 20000" className={inputCls(!!errors.minAmount)} />
            </Field>
            <Field label="Poin untuk menukar" hint="Poin yang dipotong dari saldo Member" error={errors.cost}>
              <input value={f.cost} onChange={digits("cost")} inputMode="numeric" placeholder="500" className={inputCls(!!errors.cost)} />
            </Field>
            <Field label="Stok penukaran" error={errors.stock}>
              <input value={f.stock} onChange={digits("stock")} inputMode="numeric" placeholder="100" className={inputCls(!!errors.stock)} />
            </Field>
          </div>
          <p className="text-xs text-gray-500">Voucher yang diterima Member berlaku 30 hari sejak ditukar dan hanya bisa dipakai sekali.</p>
          <div className="flex justify-end gap-2 border-t border-gray-100 pt-4 dark:border-gray-700">
            <Link href="/admin/voucher" className={btn.ghost}>Batal</Link>
            <button disabled={busy} className={btn.primary}>{busy ? "Menyimpan..." : "Simpan Voucher"}</button>
          </div>
        </div>

        <aside className="vs-card h-fit p-5">
          <h2 className="text-sm font-bold">Pratinjau untuk Member</h2>
          <div className="mt-3 rounded-xl border border-dashed border-indigo-300 p-4 text-sm">
            <p className="text-lg font-extrabold">{title}</p>
            {isPercent && <p className="mt-2 text-xs text-gray-500">Maks. potongan {idr(Number(f.maxDiscount) || 0)}</p>}
            <p className="text-xs text-gray-500">Min. pembelian {idr(Number(f.minAmount) || 0)}</p>
            <p className="mt-3 rounded-lg bg-indigo-600 py-2 text-center text-xs font-semibold text-white">Tukar {f.cost || 0} poin</p>
          </div>
        </aside>
      </form>
    </div>
  );
}
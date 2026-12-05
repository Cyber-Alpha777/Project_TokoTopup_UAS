"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ApiError, api, type Platform } from "@/lib/api";
import { useFetch } from "@/lib/useFetch";
import { ErrorBanner, Field, PageHeader, Toggle, btn, inputCls, setFlash } from "./ui";

const imageRe = /^(\/[A-Za-z0-9._\-/]+|https:\/\/\S+)$/; // sama dengan validasi backend

export default function GameForm() {
  const router = useRouter();
  const games = useFetch("admin-games", () => api.admin.games());
  const [f, setF] = useState({ name: "", platform: "" as "" | Platform, publisher: "", image_url: "", id_label: "ID Pemain", zone_label: "", popular: false });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [serverErr, setServerErr] = useState("");
  const [busy, setBusy] = useState(false);
  const set = (k: string, v: string | boolean) => setF((p) => ({ ...p, [k]: v }));

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    const er: Record<string, string> = {};
    const name = f.name.trim();
    if (name.length < 2) er.name = "Nama game wajib diisi";
    else if ((games.data ?? []).some((g) => g.name.toLowerCase() === name.toLowerCase())) er.name = "Nama game sudah terdaftar";
    if (!f.platform) er.platform = "Platform wajib dipilih";
    if (f.image_url && !imageRe.test(f.image_url)) er.image_url = "Harus berupa path (/gambar.jpg) atau URL https";
    setErrors(er);
    setServerErr("");
    if (Object.keys(er).length) return;

    setBusy(true);
    try {
      await api.admin.addGame({
        name, platform: f.platform as Platform, publisher: f.publisher.trim() || undefined, image_url: f.image_url || undefined,
        id_label: f.id_label.trim() || undefined, zone_label: f.zone_label.trim() || undefined, popular: f.popular,
      });
      setFlash(`Game ${name} berhasil ditambahkan`);
      router.push("/admin/game");
    } catch (err) {
      if (err instanceof ApiError && err.fields) setErrors(err.fields);
      else setServerErr(err instanceof Error ? err.message : "Gagal menyimpan game.");
      setBusy(false);
    }
  };

  return (
    <div>
      <Link href="/admin/game" className={btn.link}>← Kembali ke Kelola Game</Link>
      <div className="mt-3"><PageHeader title="Tambah Game" sub="Game baru berstatus Aktif, tampil di Katalog setelah punya produk" /></div>
      {(Object.keys(errors).length > 0 || serverErr) && <ErrorBanner>{serverErr || "Periksa kembali isian yang ditandai"}</ErrorBanner>}

      <form onSubmit={submit} noValidate className="grid gap-6 lg:grid-cols-[1fr_300px]">
        <div className="vs-card space-y-5 p-6">
          <Field label="Nama game" error={errors.name}>
            <input value={f.name} onChange={(e) => set("name", e.target.value)} placeholder="Contoh: Valorant" className={inputCls(!!errors.name)} />
          </Field>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Platform" error={errors.platform}>
              <select value={f.platform} onChange={(e) => set("platform", e.target.value)} className={inputCls(!!errors.platform)}>
                <option value="">Pilih platform</option><option>Mobile</option><option>PC</option><option>Mobile / PC</option>
              </select>
            </Field>
            <Field label="Publisher (opsional)" error={errors.publisher}>
              <input value={f.publisher} onChange={(e) => set("publisher", e.target.value)} placeholder="Riot Games" className={inputCls(!!errors.publisher)} />
            </Field>
          </div>
          <Field label="Gambar sampul (opsional)" hint="Path file di folder public (contoh /Mole.jpg) atau URL https. Kosong = sampul gradient otomatis" error={errors.image_url}>
            <input value={f.image_url} onChange={(e) => set("image_url", e.target.value)} placeholder="/nama-game.jpg" className={inputCls(!!errors.image_url)} />
          </Field>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Label ID pemain" error={errors.id_label}>
              <input value={f.id_label} onChange={(e) => set("id_label", e.target.value)} placeholder="ID Pemain" className={inputCls(!!errors.id_label)} />
            </Field>
            <Field label="Label ID zona (opsional)" hint="Isi jika game butuh ID Zona, contoh: ID Zona" error={errors.zone_label}>
              <input value={f.zone_label} onChange={(e) => set("zone_label", e.target.value)} placeholder="ID Zona" className={inputCls(!!errors.zone_label)} />
            </Field>
          </div>
          <div>
            <p className="mb-2 text-xs font-semibold">Tampilan</p>
            <Toggle checked={f.popular} onChange={(v) => set("popular", v)} label="Tandai sebagai game populer (tampil di beranda)" />
          </div>
          <div className="flex justify-end gap-2 border-t border-gray-100 pt-4 dark:border-gray-700">
            <Link href="/admin/game" className={btn.ghost}>Batal</Link>
            <button disabled={busy} className={btn.primary}>{busy ? "Menyimpan..." : "Simpan Game"}</button>
          </div>
        </div>

        <aside className="vs-card h-fit p-5 text-sm">
          <h2 className="font-bold">Panduan game</h2>
          <ul className="mt-3 list-disc space-y-3 pl-5 text-gray-600 dark:text-gray-400">
            <li>Nama game harus unik dan sesuai nama resmi game.</li>
            <li>Game nonaktif tidak tampil di Katalog.</li>
            <li>Setelah game disimpan, tambahkan nominal di Kelola Produk.</li>
          </ul>
        </aside>
      </form>
    </div>
  );
}
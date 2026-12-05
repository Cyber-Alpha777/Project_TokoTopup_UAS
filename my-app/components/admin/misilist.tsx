"use client";

import { useState } from "react";
import { dayKey, fmtDay } from "@/lib/games";
import { api, type Quest } from "@/lib/api";
import { useNow } from "@/lib/store";
import { useFetch } from "@/lib/useFetch";
import { ErrorBox, Loading } from "./state";
import { ErrorBanner, Field, Modal, PageHeader, Pagination, Pill, Toast, btn, inputCls, usePaged } from "./ui";

type QState = "Aktif" | "Nonaktif" | "Berakhir";
const tone = { Aktif: "green", Nonaktif: "gray", Berakhir: "red" } as const;

export default function MisiList() {
  const now = useNow();
  const res = useFetch("admin-quests", () => api.admin.quests());
  const list = res.data ?? [];
  const pg = usePaged(list, 8);

  const [toast, setToast] = useState<string | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [creating, setCreating] = useState(false);
  const [off, setOff] = useState<Quest | null>(null);
  const [del, setDel] = useState<Quest | null>(null);
  const [f, setF] = useState({ label: "", points: "", target: "", expires: "" });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = (k: string, v: string) => setF((p) => ({ ...p, [k]: v }));
  const digits = (k: string) => (e: React.ChangeEvent<HTMLInputElement>) => set(k, e.target.value.replace(/\D/g, ""));

  const expired = (q: Quest) => now > 0 && new Date(q.expires_at).getTime() <= now;
  const stateOf = (q: Quest): QState => (!q.active ? "Nonaktif" : expired(q) ? "Berakhir" : "Aktif");

  const run = async (fn: () => Promise<unknown>, ok: string) => {
    setBusy(true);
    setErr("");
    try { await fn(); setToast(ok); res.reload(); } catch (e) { setErr(e instanceof Error ? e.message : "Terjadi kesalahan."); }
    setBusy(false);
    setOff(null);
    setDel(null);
  };

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    const er: Record<string, string> = {};
    if (f.label.trim().length < 3) er.label = "Nama misi wajib diisi (min. 3 karakter)";
    if (!(Number(f.points) > 0)) er.points = "Poin harus lebih dari 0";
    if (!(Number(f.target) > 0)) er.target = "Target harus lebih dari 0";
    if (!f.expires || f.expires <= dayKey(now)) er.expires = "Tanggal berakhir harus setelah hari ini";
    setErrors(er);
    if (Object.keys(er).length) return;
    setBusy(true);
    setErr("");
    try {
      await api.admin.createQuest({ label: f.label.trim(), points: Number(f.points), target: Number(f.target), expires_at: new Date(`${f.expires}T23:59:59`).toISOString() });
      setToast(`Misi ${f.label.trim()} berhasil dibuat`);
      setCreating(false);
      setF({ label: "", points: "", target: "", expires: "" });
      res.reload();
    } catch (e2) {
      setErr(e2 instanceof Error ? e2.message : "Gagal membuat misi.");
    }
    setBusy(false);
  };

  return (
    <div>
      <PageHeader title="Kelola Misi" sub="Misi menghitung pesanan Berhasil milik Member; misi selesai memberi poin"
        right={<button onClick={() => { setErrors({}); setCreating(true); }} className={btn.primary}>+ Tambah Misi</button>} />
      <Toast message={toast} onClose={() => setToast(null)} />
      {err && <ErrorBanner>{err}</ErrorBanner>}

      {res.loading ? <Loading /> : res.error ? <ErrorBox error={res.error} onRetry={res.reload} /> : (
        <div className="vs-card overflow-hidden">
          <div className="overflow-x-auto">
            <table className="ad-table">
              <thead><tr><th>Misi</th><th>Target</th><th>Poin</th><th>Berlaku s.d.</th><th>Status</th><th>Aksi</th></tr></thead>
              <tbody>
                {pg.slice.map((q) => {
                  const st = stateOf(q);
                  const deletable = st !== "Aktif";
                  return (
                    <tr key={q.id}>
                      <td className="font-semibold">{q.label}</td>
                      <td>{q.target} pesanan</td>
                      <td>+{q.points} Pt</td>
                      <td className="whitespace-nowrap">{fmtDay(q.expires_at.slice(0, 10))}</td>
                      <td><Pill tone={tone[st]}>{st}</Pill></td>
                      <td className="whitespace-nowrap">
                        {q.active && !expired(q) && <button onClick={() => setOff(q)} className="text-sm font-semibold text-red-600 hover:underline">Nonaktifkan</button>}
                        {q.active && !expired(q) && deletable && <span className="mx-2 text-gray-300">|</span>}
                        {deletable
                          ? <button onClick={() => setDel(q)} className="text-sm font-semibold text-red-600 hover:underline">Hapus</button>
                          : <span className="ml-2 text-xs text-gray-400">Hapus setelah nonaktif/berakhir</span>}
                      </td>
                    </tr>
                  );
                })}
                {pg.slice.length === 0 && <tr><td colSpan={6} className="py-10 text-center text-gray-500">Belum ada misi.</td></tr>}
              </tbody>
            </table>
          </div>
          <Pagination p={pg} total={list.length} noun="misi" />
        </div>
      )}

      {creating && (
        <Modal title="Tambah Misi" onClose={() => setCreating(false)}>
          <form onSubmit={create} noValidate className="space-y-4">
            <Field label="Nama misi" error={errors.label}>
              <input value={f.label} onChange={(e) => set("label", e.target.value)} placeholder="Selesaikan 3 pesanan" className={inputCls(!!errors.label)} />
            </Field>
            <div className="grid gap-4 sm:grid-cols-2">
              <Field label="Target (jumlah pesanan)" error={errors.target}>
                <input value={f.target} onChange={digits("target")} inputMode="numeric" placeholder="3" className={inputCls(!!errors.target)} />
              </Field>
              <Field label="Hadiah poin" error={errors.points}>
                <input value={f.points} onChange={digits("points")} inputMode="numeric" placeholder="250" className={inputCls(!!errors.points)} />
              </Field>
            </div>
            <Field label="Berlaku sampai" error={errors.expires}>
              <input type="date" value={f.expires} min={dayKey(now)} onChange={(e) => set("expires", e.target.value)} className={inputCls(!!errors.expires)} />
            </Field>
            <div className="flex justify-end gap-2 pt-2">
              <button type="button" onClick={() => setCreating(false)} className={btn.ghost}>Batal</button>
              <button disabled={busy} className={btn.primary}>{busy ? "Menyimpan..." : "Simpan Misi"}</button>
            </div>
          </form>
        </Modal>
      )}

      {off && (
        <Modal title="Nonaktifkan Misi?" onClose={() => setOff(null)}
          footer={<><button onClick={() => setOff(null)} className={btn.ghost}>Batal</button>
            <button disabled={busy} onClick={() => run(() => api.admin.deactivateQuest(off.id), `Misi ${off.label} dinonaktifkan`)} className={btn.danger}>Ya, Nonaktifkan</button></>}>
          <p className="text-sm text-gray-600 dark:text-gray-300">Misi {off.label} tidak lagi menambah progres Member. Poin yang sudah dibagikan tidak ditarik.</p>
        </Modal>
      )}
      {del && (
        <Modal title="Hapus Misi?" onClose={() => setDel(null)}
          footer={<><button onClick={() => setDel(null)} className={btn.ghost}>Batal</button>
            <button disabled={busy} onClick={() => run(() => api.admin.deleteQuest(del.id), `Misi ${del.label} dihapus`)} className={btn.danger}>Ya, Hapus</button></>}>
          <p className="text-sm text-gray-600 dark:text-gray-300">Misi {del.label} beserta progres semua Member akan dihapus dan tidak bisa dikembalikan.</p>
        </Modal>
      )}
    </div>
  );
}
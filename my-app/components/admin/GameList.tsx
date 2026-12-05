"use client";

import { useState } from "react";
import Link from "next/link";
import GameCover from "@/components/GameCover";
import type { Game as UiGame } from "@/lib/games";
import { api, type Game } from "@/lib/api";
import { useFetch } from "@/lib/useFetch";
import { ErrorBox, Loading } from "./state";
import { ErrorBanner, PageHeader, Pagination, Pill, Toast, btn, inputCls, takeFlash, usePaged } from "./ui";

const hueOf = (s: string) => [...s].reduce((a, c) => (a * 31 + c.charCodeAt(0)) % 360, 7);
const asGame = (g: Game): UiGame => ({
  id: String(g.id), name: g.name, publisher: g.publisher, image: g.image_url || undefined,
  hue: hueOf(g.name), idLabel: g.id_label, categories: [],
});

export default function GameList() {
  const res = useFetch("admin-catalog", () => Promise.all([api.admin.games(), api.admin.products()]));
  const games = res.data?.[0] ?? [];
  const products = res.data?.[1] ?? [];

  const [q, setQ] = useState("");
  const [status, setStatus] = useState("");
  const [toast, setToast] = useState<string | null>(takeFlash);
  const [busyId, setBusyId] = useState<number | null>(null);
  const [err, setErr] = useState("");

  const count = (id: number) => products.filter((p) => p.game_id === id).length;
  const list = games.filter((g) => (!status || (status === "on") === g.active) && g.name.toLowerCase().includes(q.trim().toLowerCase()));
  const pg = usePaged(list, 8);

  const toggle = async (g: Game) => {
    setBusyId(g.id);
    setErr("");
    try {
      await api.admin.setGameActive(g.id, !g.active);
      setToast(`Game ${g.name} ${g.active ? "dinonaktifkan" : "diaktifkan"}`);
      res.reload();
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Gagal mengubah status game.");
    }
    setBusyId(null);
  };

  return (
    <div>
      <PageHeader title="Kelola Game" sub="Tambah game baru atau aktif/nonaktifkan game di Katalog"
        right={<Link href="/admin/game/baru" className={btn.primary}>+ Tambah Game</Link>} />
      <Toast message={toast} onClose={() => setToast(null)} />
      {err && <ErrorBanner>{err}</ErrorBanner>}

      <div className="mb-3 flex flex-wrap items-center gap-3">
        <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Cari nama game..." className={`${inputCls()} max-w-xs`} />
        <select value={status} onChange={(e) => setStatus(e.target.value)} className={`${inputCls()} w-auto`} aria-label="Status">
          <option value="">Semua Status</option><option value="on">Aktif</option><option value="off">Nonaktif</option>
        </select>
      </div>
      <p className="mb-3 text-xs text-gray-500">Game nonaktif tidak tampil di Katalog dan order baru untuk game ini ditolak. Pesanan yang sudah dibuat tidak terpengaruh.</p>

      {res.loading ? <Loading /> : res.error ? <ErrorBox error={res.error} onRetry={res.reload} /> : (
        <div className="vs-card overflow-hidden">
          <div className="overflow-x-auto">
            <table className="ad-table">
              <thead><tr><th>Game</th><th>Platform</th><th>Publisher</th><th>Jumlah Produk</th><th>Status</th><th>Aksi</th></tr></thead>
              <tbody>
                {pg.slice.map((g) => (
                  <tr key={g.id}>
                    <td><div className="flex items-center gap-3"><GameCover game={asGame(g)} className="h-9 w-9 rounded-lg text-xs" /><span className="font-semibold">{g.name}</span></div></td>
                    <td>{g.platform}</td>
                    <td>{g.publisher || "-"}</td>
                    <td>{count(g.id)} produk</td>
                    <td><Pill tone={g.active ? "green" : "gray"}>{g.active ? "Aktif" : "Nonaktif"}</Pill></td>
                    <td>
                      <button disabled={busyId === g.id} onClick={() => toggle(g)} className={g.active ? "text-sm font-semibold text-red-600 hover:underline disabled:opacity-50" : `${btn.link} disabled:opacity-50`}>
                        {g.active ? "Nonaktifkan" : "Aktifkan"}
                      </button>
                    </td>
                  </tr>
                ))}
                {pg.slice.length === 0 && <tr><td colSpan={6} className="py-10 text-center text-gray-500">Tidak ada game yang cocok.</td></tr>}
              </tbody>
            </table>
          </div>
          <Pagination p={pg} total={list.length} noun="game" />
        </div>
      )}
    </div>
  );
}
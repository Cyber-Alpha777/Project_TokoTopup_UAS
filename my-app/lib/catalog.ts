"use client";

import { useMemo, useSyncExternalStore } from "react";
import { api, type CatalogGame } from "./api";
import type { Game, Item } from "./games";

const hueOf = (s: string) => [...s].reduce((a, c) => (a * 31 + c.charCodeAt(0)) % 360, 7);

/** Bentuk respons /catalog -> bentuk Game yang dipakai komponen UI (id dijadikan string). */
export function toGame(g: CatalogGame): Game {
  const cats = new Map<string, Item[]>();
  for (const p of g.products) {
    const list = cats.get(p.category) ?? [];
    list.push({ id: String(p.id), label: p.label, price: p.price, oldPrice: p.old_price > 0 ? p.old_price : undefined });
    cats.set(p.category, list);
  }
  return {
    id: String(g.id), name: g.name, publisher: g.publisher || g.platform,
    image: g.image_url || undefined, hue: hueOf(g.name), popular: g.popular,
    idLabel: g.id_label, zoneLabel: g.zone_label || undefined,
    categories: [...cats].map(([name, items]) => ({ name, items })),
  };
}

type CatState = { games: Game[]; loading: boolean; error: string | null };
const SERVER: CatState = { games: [], loading: true, error: null };
let state: CatState = SERVER;
const listeners = new Set<() => void>();
let started = false;

export async function reloadCatalog() {
  try {
    state = { games: (await api.catalog.all()).map(toGame), loading: false, error: null };
  } catch (e) {
    state = { games: [], loading: false, error: e instanceof Error ? e.message : "Gagal memuat katalog" };
  }
  listeners.forEach((l) => l());
}

function subscribe(cb: () => void) {
  listeners.add(cb);
  if (!started) { started = true; void reloadCatalog(); }
  return () => { listeners.delete(cb); };
}

export const useCatalogState = () => useSyncExternalStore(subscribe, () => state, () => SERVER);
export const useCatalog = () => useCatalogState().games;

/** item bertanda harga coret = "Tawaran Spesial" */
export function useDeals() {
  const games = useCatalog();
  return useMemo(
    () => games.flatMap((g) => g.categories.flatMap((c) => c.items.filter((i) => i.oldPrice).map((i) => ({ game: g, item: i })))),
    [games],
  );
}
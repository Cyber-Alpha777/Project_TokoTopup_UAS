"use client";

import { useSyncExternalStore } from "react";
import { api, type User } from "./api";

/** Sesi login dari backend (cookie HttpOnly). Tema gelap/terang tetap di lib/store.ts. */

type Session = { user: User | null; points: number; loading: boolean };
export type Account = User & { points: number };

const SERVER: Session = { user: null, points: 0, loading: true };
let state: Session = SERVER;
const listeners = new Set<() => void>();
let started = false;

function set(next: Partial<Session>) {
  state = { ...state, ...next };
  listeners.forEach((l) => l());
}

/** Baca ulang sesi dari /auth/me (401 = belum login). */
export async function refreshSession() {
  try {
    const user = await api.auth.me();
    let points = 0;
    if (user.role === "member") points = (await api.rewards.points().catch(() => ({ points: 0 }))).points;
    set({ user, points, loading: false });
  } catch {
    set({ user: null, points: 0, loading: false });
  }
}

export async function refreshPoints() {
  if (state.user?.role !== "member") return;
  try {
    set({ points: (await api.rewards.points()).points });
  } catch { /* abaikan */ }
}

function subscribe(cb: () => void) {
  listeners.add(cb);
  if (!started) { started = true; void refreshSession(); }
  return () => { listeners.delete(cb); };
}

export const useSession = () => useSyncExternalStore(subscribe, () => state, () => SERVER);

export function useAccount(): Account | null {
  const s = useSession();
  return s.user ? { ...s.user, points: s.points } : null;
}

export async function login(email: string, password: string): Promise<User> {
  const user = await api.auth.login(email, password);
  await refreshSession();
  return user;
}

export async function register(input: Parameters<typeof api.auth.register>[0]): Promise<User> {
  const user = await api.auth.register(input);
  await refreshSession();
  return user;
}

export async function logout() {
  await api.auth.logout().catch(() => undefined);
  set({ user: null, points: 0, loading: false });
}
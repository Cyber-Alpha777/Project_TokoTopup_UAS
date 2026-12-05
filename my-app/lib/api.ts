// Klien API untuk backend Go (Vouch Store). Cookie sesi bersifat HttpOnly, jadi semua
// request memakai credentials: "include". Set NEXT_PUBLIC_API_URL di .env.local
// (default http://localhost:8080). Pastikan FRONTEND_ORIGIN di backend sama dengan origin Next.js.

const BASE = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

/* ---------------- tipe (mengikuti respons backend) ---------------- */

export type Role = "member" | "admin";
export type Platform = "Mobile" | "PC" | "Mobile / PC";
// backend: pending, sending, completed, cancelled
export type OrderStatus = "pending" | "sending" | "completed" | "cancelled";

export interface User { id: number; name: string; email: string; birth_date: string; whatsapp: string; role: Role }
export interface Game {
  id: number; name: string; active: boolean; publisher: string; platform: Platform;
  image_url: string; id_label: string; zone_label: string; popular: boolean;
}
export interface Product { id: number; game_id: number; label: string; price: number; active: boolean; category: string; old_price: number }
export interface CatalogGame extends Game { products: Product[] }
export interface Order {
  id: number; buyer_id: number; product_id: number;
  game_id?: number; game_name?: string; product_label?: string; // terisi pada detail dan daftar
  in_game_id: string; zone_id?: string; price: number; status: OrderStatus; created_at: string;
}
export interface AdminOrder extends Order { buyer_name: string; buyer_email: string }
export interface Payment { id: number; order_id: number; method: string; amount: number; status: "waiting" | "success" | "failed"; paid_at: string | null }
export interface Voucher {
  id: number; code: string; discount: number; percent: number; max_discount: number; min_amount: number;
  quota: number; expires_at: string; owner_id: number | null; active: boolean;
}
export interface Quest { id: number; label: string; points: number; target: number; expires_at: string; active: boolean }
export interface Progress { id: number; user_id: number; quest_id: number; current: number; completed: boolean }
export interface Offer { id: number; label: string; value: number; percent: number; max_discount: number; min_amount: number; cost: number; stock: number; active: boolean }
export interface Exchange { id: number; offer_id: number; cost: number; exchanged_at: string }
export interface Page<T> { data: T[]; page: number; page_size: number; total: number }

export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string, public fields?: Record<string, string>) {
    super(message);
  }
}

/* ---------------- fetch dasar ---------------- */

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(`${BASE}/api/v1${path}`, {
    method,
    credentials: "include",
    headers: body !== undefined ? { "Content-Type": "application/json" } : undefined,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });
  if (res.status === 204) return undefined as T;
  const data = await res.json().catch(() => null);
  if (!res.ok) {
    const e = data?.error;
    throw new ApiError(res.status, e?.code ?? "unknown", e?.message ?? "Terjadi kesalahan", e?.fields);
  }
  return data as T;
}

const get = <T>(p: string) => request<T>("GET", p);
const post = <T>(p: string, b?: unknown) => request<T>("POST", p, b ?? {});
const qs = (o: Record<string, string | number | undefined>) => {
  const s = new URLSearchParams();
  for (const [k, v] of Object.entries(o)) if (v !== undefined && v !== "") s.set(k, String(v));
  const t = s.toString();
  return t ? `?${t}` : "";
};

/* ---------------- util tampilan ---------------- */

/** Status backend -> status yang dipakai UI lama (pending, sending, success, failed). */
export const uiStatus = (s: OrderStatus) =>
  ({ pending: "pending", sending: "sending", completed: "success", cancelled: "failed" } as const)[s];

/** Pratinjau potongan voucher; rumusnya sama dengan Voucher.DiscountFor di backend. */
export const voucherDiscount = (v: Pick<Voucher, "discount" | "percent" | "max_discount">, amount: number) =>
  v.percent > 0 ? Math.min(Math.floor((amount * v.percent) / 100), v.max_discount) : v.discount;

/* ---------------- endpoint ---------------- */

export const api = {
  auth: {
    register: (b: { name: string; email: string; password: string; birth_date: string; whatsapp: string }) => post<User>("/auth/register", b),
    login: (email: string, password: string) => post<User>("/auth/login", { email, password }),
    logout: () => post<void>("/auth/logout"),
    me: () => get<User>("/auth/me"), // 401 = belum login
  },
  catalog: {
    all: () => get<CatalogGame[]>("/catalog"),
    games: () => get<Game[]>("/games"),
    products: (gameId: number) => get<Product[]>(`/games/${gameId}/products`),
  },
  orders: {
    create: (b: { product_id: number; in_game_id: string; zone_id?: string }) => post<Order>("/orders", b),
    list: (p: { status?: OrderStatus; page?: number; page_size?: number } = {}) => get<Page<Order>>(`/orders${qs(p)}`),
    get: (id: number) => get<Order>(`/orders/${id}`),
    cancel: (id: number) => post<Order>(`/orders/${id}/cancel`),
    applyVoucher: (id: number, code: string) => post<Order>(`/orders/${id}/voucher`, { code }),
    pay: (id: number, method: string) => post<Payment>(`/orders/${id}/payments`, { method }),
    payments: (id: number) => get<Payment[]>(`/orders/${id}/payments`),
  },
  payments: {
    confirm: (id: number) => post<Payment>(`/payments/${id}/confirm`), // simulasi (PAYMENT_SIMULATION=true)
  },
  rewards: {
    points: () => get<{ points: number }>("/points"),
    quests: () => get<Quest[]>("/quests"),
    progress: () => get<Progress[]>("/quests/progress"),
    offers: () => get<Offer[]>("/offers"),
    exchange: (offerId: number) => post<{ exchange: Exchange; voucher: Voucher }>(`/offers/${offerId}/exchange`),
    exchanges: () => get<Exchange[]>("/exchanges"),
    myVouchers: () => get<Voucher[]>("/vouchers/mine"),
  },
  admin: {
    orders: (p: { status?: OrderStatus; page?: number; page_size?: number } = {}) => get<Page<AdminOrder>>(`/admin/orders${qs(p)}`),
    order: (id: number) => get<AdminOrder>(`/orders/${id}`), 
    completeOrder: (id: number) => post<Order>(`/admin/orders/${id}/complete`),

    games: () => get<Game[]>("/admin/games"),
    addGame: (b: { name: string; publisher?: string; platform?: Platform; image_url?: string; id_label?: string; zone_label?: string; popular?: boolean }) => post<Game>("/admin/games", b),
    setGameActive: (id: number, active: boolean) => post<Game>(`/admin/games/${id}/${active ? "activate" : "deactivate"}`),

    products: (gameId?: number) => get<Product[]>(`/admin/products${qs({ game_id: gameId })}`),
    addProduct: (gameId: number, b: { label: string; price: number; category?: string; old_price?: number }) => post<Product>(`/admin/games/${gameId}/products`, b),
    updatePrice: (id: number, price: number) => request<Product>("PATCH", `/admin/products/${id}`, { price }),
    updateProduct: (id: number, b: { label: string; category: string; price: number; old_price?: number }) => request<Product>("PUT", `/admin/products/${id}`, b),
    setProductActive: (id: number, active: boolean) => post<Product>(`/admin/products/${id}/${active ? "activate" : "deactivate"}`),

    vouchers: (p: { page?: number; page_size?: number } = {}) => get<Page<Voucher>>(`/admin/vouchers${qs(p)}`),
    createVoucher: (b: { code: string; discount?: number; percent?: number; max_discount?: number; min_amount?: number; quota: number; expires_at: string; owner_id?: number }) => post<Voucher>("/admin/vouchers", b),

    quests: () => get<Quest[]>("/admin/quests"),
    createQuest: (b: { label: string; points: number; target: number; expires_at: string }) => post<Quest>("/admin/quests", b),
    deactivateQuest: (id: number) => post<Quest>(`/admin/quests/${id}/deactivate`),
    deleteQuest: (id: number) => request<void>("DELETE", `/admin/quests/${id}`),

    offers: () => get<Offer[]>("/admin/offers"),
    createOffer: (b: { label: string; value?: number; percent?: number; max_discount?: number; min_amount?: number; cost: number; stock: number }) => post<Offer>("/admin/offers", b),
    deactivateOffer: (id: number) => post<Offer>(`/admin/offers/${id}/deactivate`),
  },
};

/* ---------------- alur checkout ---------------- */

/**
 * Alur pembelian: buat order -> pasang voucher (opsional) -> mulai pembayaran.
 * Jika langkah setelah order gagal, order dibatalkan agar voucher dilepas kembali.
 * Order baru "completed" setelah pembayaran dikonfirmasi lalu admin menyelesaikannya.
 */
export async function checkout(i: { productId: number; inGameId: string; zoneId?: string; method: string; voucherCode?: string }) {
  let order = await api.orders.create({ product_id: i.productId, in_game_id: i.inGameId, zone_id: i.zoneId || undefined });
  try {
    if (i.voucherCode) order = await api.orders.applyVoucher(order.id, i.voucherCode);
    const payment = await api.orders.pay(order.id, i.method);
    return { order, payment };
  } catch (e) {
    await api.orders.cancel(order.id).catch(() => undefined);
    throw e;
  }
}
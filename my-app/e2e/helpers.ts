import { expect, Page } from "@playwright/test";
import path from "path";

export const PASSWORD = "password123";
export const ADMIN_EMAIL = "admin@vouchstore.local";
export const AUTH_DIR = path.join(__dirname, ".auth");
export const MEMBER_STATE = path.join(AUTH_DIR, "member.json");
export const ADMIN_STATE = path.join(AUTH_DIR, "admin.json");

export const unique = () => `e2e-${Date.now()}-${Math.floor(Math.random() * 1e4)}@example.com`;

export async function registerViaUI(page: Page, email: string) {
  await page.goto("/register");
  await page.getByPlaceholder("Raka", { exact: true }).fill("Penguji E2E");
  await page.getByPlaceholder("raka@gmail.com").fill(email);
  await page.getByLabel("Tanggal Lahir").fill("2004-05-05");
  await page.getByPlaceholder("081234567890").fill("081234567890");
  await page.getByPlaceholder("Minimal 8 karakter").fill(PASSWORD);
  await page.getByPlaceholder("Ulangi kata sandi").fill(PASSWORD);
  await page.getByRole("checkbox").check();
  await page.getByRole("button", { name: "Daftar", exact: true }).click();
}

export async function loginViaUI(page: Page, email: string, password: string) {
  await page.goto("/login");
  await page.getByPlaceholder("nama@email.com").fill(email);
  await page.getByPlaceholder("Kata sandi").fill(password);
  await page.getByRole("button", { name: "Masuk", exact: true }).click();
}

/** Buka halaman top up Free Fire (dari seed, tanpa ID Zona) lewat katalog. */
export async function openFreeFire(page: Page) {
  await page.goto("/katalog");
  await page.getByRole("link", { name: /Free Fire/ }).click();
  await expect(page).toHaveURL(/\/game\/\d+/);
  await expect(page.getByPlaceholder("12345678")).toBeVisible();
}

/** Isi form top up lalu tekan Beli. `item` = awal nama nominal, mis. "50 Diamonds". */
export async function fillTopup(page: Page, item: string, method = "QRIS") {
  await page.getByPlaceholder("12345678").fill("123456789");
  await page.getByRole("button", { name: new RegExp(`^${item}`) }).click();
  await page.getByRole("button", { name: method, exact: true }).click();
}

/** Beli Sekarang, tunggu halaman status, kembalikan nomor pesanan. */
export async function submitOrder(page: Page): Promise<number> {
  await page.getByRole("button", { name: "Beli Sekarang" }).click();
  await expect(page).toHaveURL(/\/status\/\d+/);
  return Number(page.url().match(/\/status\/(\d+)/)![1]);
}

/** Member membayar (simulasi) lewat tombol "Cek Status Pembayaran" di halaman status. */
export async function payOrder(page: Page) {
  await page.getByRole("button", { name: "Cek Status Pembayaran" }).click();
  await expect(page.getByRole("heading", { name: "Pesanan Diproses" })).toBeVisible();
}

/** Tanggal yyyy-mm-dd, `days` hari dari sekarang. */
export const dateInDays = (days: number) => {
  const d = new Date(Date.now() + days * 864e5);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
};

import { test, expect } from "@playwright/test";
import { MEMBER_STATE, fillTopup, openFreeFire, payOrder, submitOrder } from "./helpers";

// Fitur: Pesanan, Pembayaran, Riwayat (member)
test.describe("member: top up", () => {
  test.use({ storageState: MEMBER_STATE });

  test("member membuat pesanan, membayar, lalu pesanan muncul di riwayat", async ({ page }) => {
    await openFreeFire(page);
    await fillTopup(page, "5 Diamonds", "QRIS");
    const id = await submitOrder(page);

    await expect(page.getByRole("heading", { name: "Menunggu Pembayaran" })).toBeVisible();
    await expect(page.getByText("Kode QRIS")).toBeVisible();

    await payOrder(page); // pembayaran simulasi -> status Diproses

    await page.goto("/riwayat");
    const item = page.getByRole("listitem").filter({ hasText: `#${id}` });
    await expect(item).toContainText("Free Fire");
    await expect(item).toContainText("Diproses");

    await item.getByRole("link", { name: "Detail" }).click();
    await expect(page).toHaveURL(`/riwayat/${id}`);
    await expect(page.getByText(`#${id}`, { exact: true })).toBeVisible();
  });

  test("member membatalkan pesanan yang belum dibayar", async ({ page }) => {
    await openFreeFire(page);
    await fillTopup(page, "5 Diamonds", "DANA");
    const id = await submitOrder(page);

    await page.getByRole("button", { name: "Batalkan pesanan ini" }).click();
    await expect(page.getByRole("heading", { name: "Pesanan Dibatalkan" })).toBeVisible();

    await page.goto("/riwayat");
    await expect(page.getByRole("listitem").filter({ hasText: `#${id}` })).toContainText("Dibatalkan");
  });

  test("ID pemain tidak valid ditolak dan tidak membuat pesanan", async ({ page }) => {
    await openFreeFire(page);
    await page.getByPlaceholder("12345678").fill("ab"); // minimal 4 karakter
    await page.getByRole("button", { name: /^5 Diamonds/ }).click();
    await page.getByRole("button", { name: "QRIS", exact: true }).click();
    await page.getByRole("button", { name: "Beli Sekarang" }).click();

    await expect(page.getByText("Format ID belum benar")).toBeVisible();
    await expect(page).toHaveURL(/\/game\/\d+/); // tetap di halaman top up
  });
});

// Fitur: akses tamu (tanpa login)
test.describe("pengunjung", () => {
  test("tamu yang menekan Beli diarahkan ke halaman login", async ({ page }) => {
    await openFreeFire(page);
    await page.getByRole("button", { name: "Masuk untuk Membeli" }).click();
    await expect(page).toHaveURL(/\/login/);
  });

  test("riwayat dan voucher hanya untuk member", async ({ page }) => {
    for (const path of ["/riwayat", "/voucher"]) {
      await page.goto(path);
      await expect(page.getByText("Halaman khusus Member")).toBeVisible();
    }
  });
});

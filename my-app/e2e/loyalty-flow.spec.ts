import { test, expect } from "@playwright/test";
import { ADMIN_STATE, MEMBER_STATE, dateInDays, fillTopup, openFreeFire, payOrder, submitOrder } from "./helpers";

test.skip(!process.env.SEED_PASSWORD, "SEED_PASSWORD belum di-set");
test.use({ storageState: MEMBER_STATE });

// Alur lintas peran: admin membuat misi + voucher -> member top up -> admin menyelesaikan
// pesanan -> poin masuk -> member menukar poin -> member memakai voucher di top up berikutnya.
test("misi, poin, tukar voucher, dan pakai voucher saat top up", async ({ page, browser, baseURL }) => {
  test.setTimeout(120_000);
  const stamp = Date.now();
  const questLabel = `Misi E2E ${stamp}`;
  const offerLabel = `Voucher E2E ${stamp}`;

  const adminCtx = await browser.newContext({ baseURL, storageState: ADMIN_STATE });
  const admin = await adminCtx.newPage();

  // 1) admin membuat misi (1 pesanan = 10 poin) dan voucher tukar poin (10 poin = diskon 10%)
  await admin.goto("/admin/misi");
  await admin.getByRole("button", { name: "+ Tambah Misi" }).click();
  await admin.getByLabel("Nama misi").fill(questLabel);
  await admin.getByLabel("Target").fill("1");
  await admin.getByLabel("Hadiah poin").fill("10");
  await admin.getByLabel("Berlaku sampai").fill(dateInDays(30));
  await admin.getByRole("button", { name: "Simpan Misi" }).click();
  await expect(admin.getByRole("status")).toContainText(`Misi ${questLabel} berhasil dibuat`);

  await admin.goto("/admin/voucher/baru");
  await admin.getByLabel("Nama voucher").fill(offerLabel);
  await admin.getByLabel("Nilai diskon").fill("10");
  await admin.getByLabel("Maksimal potongan").fill("5000");
  await admin.getByLabel("Minimal pembelian").fill("0");
  await admin.getByLabel("Poin untuk menukar").fill("10");
  await admin.getByLabel("Stok penukaran").fill("5");
  await admin.getByRole("button", { name: "Simpan Voucher" }).click();
  await expect(admin).toHaveURL(/\/admin\/voucher\/?$/);

  // 2) member top up dan membayar
  await openFreeFire(page);
  await fillTopup(page, "5 Diamonds", "QRIS");
  const orderId = await submitOrder(page);
  await payOrder(page);

  // 3) admin menyelesaikan pesanan (item terkirim)
  await admin.goto(`/admin/pesanan/${orderId}`);
  await admin.getByRole("button", { name: "Selesaikan Pesanan (item terkirim)" }).click();
  await expect(admin.getByRole("status")).toContainText("Pesanan diselesaikan");

  // 4) member: misi selesai dan poin masuk
  await page.goto("/voucher");
  const quest = page.locator(".vs-card", { hasText: questLabel });
  await expect(quest).toContainText("Selesai, poin sudah masuk");
  const pointsOf = async () => Number((await page.getByText(/Saldo poin:/).innerText()).match(/(\d+)\s*Pt/)![1]);
  const before = await pointsOf();
  expect(before).toBeGreaterThanOrEqual(10);

  // 5) member menukar poin dengan voucher
  await page.locator(".vs-card", { hasText: offerLabel }).getByRole("button", { name: "Tukar" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Tukar" }).click();
  await expect(page.getByRole("status")).toContainText("Berhasil!");
  await expect.poll(pointsOf).toBe(before - 10);

  // 6) member memakai voucher di top up berikutnya: 50 Diamonds IDR 7.500 -> diskon 10% = IDR 6.750
  await openFreeFire(page);
  await fillTopup(page, "50 Diamonds", "QRIS");
  await page.getByRole("button", { name: /Pilih voucher yang tersedia/ }).click();
  await page.getByRole("button", { name: /Diskon 10%/ }).first().click();
  await page.getByRole("button", { name: "Pakai Voucher" }).click();
  await expect(page.getByText("Hemat IDR 750")).toBeVisible();
  await expect(page.getByText("IDR 6.750")).toBeVisible();

  const orderId2 = await submitOrder(page);
  await expect(page.getByText("Total (setelah voucher)")).toBeVisible();
  await expect(page.getByText("IDR 6.750").first()).toBeVisible();

  // bersihkan: batalkan pesanan kedua dan nonaktifkan misi agar tidak mengganggu data lain
  await page.getByRole("button", { name: "Batalkan pesanan ini" }).click();
  await expect(page.getByRole("heading", { name: "Pesanan Dibatalkan" })).toBeVisible();
  expect(orderId2).toBeGreaterThan(orderId);

  await admin.goto("/admin/misi");
  await admin.getByRole("row", { name: new RegExp(questLabel) }).getByRole("button", { name: "Nonaktifkan" }).click();
  await admin.getByRole("button", { name: "Ya, Nonaktifkan" }).click();
  await adminCtx.close();
});

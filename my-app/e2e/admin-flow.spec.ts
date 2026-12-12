import { test, expect } from "@playwright/test";
import { ADMIN_STATE } from "./helpers";

test.skip(!process.env.SEED_PASSWORD, "SEED_PASSWORD belum di-set");
test.use({ storageState: ADMIN_STATE });

// Fitur: Kelola katalog (game dan produk)
test("admin menambah game dan produk, tampil di katalog, lalu menonaktifkannya", async ({ page }) => {
  const game = `E2E Game ${Date.now()}`;

  // tambah game
  await page.goto("/admin/game/baru");
  await page.getByPlaceholder("Contoh: Valorant").fill(game);
  await page.getByLabel("Platform").selectOption("Mobile");
  await page.getByPlaceholder("Riot Games").fill("Penerbit E2E");
  await page.getByPlaceholder("ID Pemain").fill("ID Pemain");
  await page.getByRole("button", { name: "Simpan Game" }).click();
  await expect(page).toHaveURL(/\/admin\/game\/?$/);

  // tambah produk untuk game itu
  await page.goto("/admin/produk/baru");
  await page.locator("select").first().selectOption({ label: game });
  await page.getByLabel("Nama produk / nominal").fill("100 Gems");
  await page.getByLabel("Kategori").fill("Gems");
  await page.getByLabel("Harga jual").fill("15000");
  await page.getByRole("button", { name: "Simpan Produk" }).click();
  await expect(page).toHaveURL(/\/admin\/produk\/?$/);

  // tampil di katalog publik dengan produknya
  await page.goto("/katalog");
  await page.getByRole("link", { name: new RegExp(game) }).click();
  await expect(page.getByRole("button", { name: /^100 Gems/ })).toBeVisible();

  // nonaktifkan game -> hilang dari katalog
  await page.goto("/admin/game");
  await page.getByPlaceholder("Cari nama game...").fill(game);
  await page.getByRole("row", { name: new RegExp(game) }).getByRole("button", { name: "Nonaktifkan" }).click();
  await expect(page.getByRole("row", { name: new RegExp(game) })).toContainText("Nonaktif");

  await page.goto("/katalog");
  await expect(page.getByRole("heading", { name: "Katalog Game" })).toBeVisible();
  await expect(page.getByRole("link", { name: new RegExp(game) })).toHaveCount(0);
});

// Fitur: validasi form admin
test("admin tidak bisa menyimpan voucher dengan form kosong", async ({ page }) => {
  await page.goto("/admin/voucher/baru");
  await page.getByRole("button", { name: "Simpan Voucher" }).click();
  await expect(page.getByText("Nama voucher wajib diisi")).toBeVisible();
  await expect(page).toHaveURL(/\/admin\/voucher\/baru/);
});

import { defineConfig } from "@playwright/test";

// Frontend (localhost:3000) dan backend (localhost:8080) harus sudah berjalan,
// database sudah dimigrasi, `go run ./cmd/seed` sudah pernah dijalankan,
// dan backend memakai PAYMENT_SIMULATION=true.
export default defineConfig({
  testDir: "./e2e",
  timeout: 30_000,
  workers: 1, // register/login dibatasi 10 kali per menit per IP
  globalSetup: "./e2e/global-setup.ts", // daftar 1 member + login 1 admin, dipakai bersama
  reporter: [["list"], ["html", { open: "never" }]],
  use: {
    baseURL: process.env.E2E_BASE_URL ?? "http://localhost:3000",
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
  },
});

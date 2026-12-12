import { chromium, FullConfig } from "@playwright/test";
import fs from "fs";
import { ADMIN_EMAIL, ADMIN_STATE, AUTH_DIR, MEMBER_STATE, loginViaUI, registerViaUI, unique } from "./helpers";

// Register/login dibatasi 10x per menit per IP, jadi akun dibuat SEKALI di sini
// lalu sesinya (cookie) dipakai ulang oleh spec lain lewat storageState.
export default async function globalSetup(config: FullConfig) {
  const baseURL = config.projects[0].use.baseURL!;
  fs.mkdirSync(AUTH_DIR, { recursive: true });
  const browser = await chromium.launch();

  const member = await browser.newPage({ baseURL });
  await registerViaUI(member, unique());
  await member.waitForURL(baseURL + "/");
  await member.context().storageState({ path: MEMBER_STATE });
  await member.close();

  const seedPassword = process.env.SEED_PASSWORD;
  if (seedPassword) {
    const admin = await browser.newPage({ baseURL });
    await loginViaUI(admin, ADMIN_EMAIL, seedPassword);
    await admin.waitForURL(/\/admin/);
    await admin.context().storageState({ path: ADMIN_STATE });
    await admin.close();
  }
  await browser.close();
}

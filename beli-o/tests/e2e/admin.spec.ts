import AxeBuilder from "@axe-core/playwright";
import { expect, type Page, test } from "@playwright/test";

// Butuh data dari `npm run db:seed`. Andi (penjual) belum terverifikasi di seed; spec ini mengajukan verifikasinya,
// lalu admin menyetujuinya lewat UI. Langkah yang sudah pernah dijalankan pada basis data yang sama dilewati.
const slow = { timeout: 30_000 };
async function login(page: Page, email: string, password: string) {
  await page.goto("/login");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Masuk" }).click();
  await page.waitForURL((u) => !u.pathname.startsWith("/login"), slow);
}
const adminPw = process.env.SEED_ADMIN_PASSWORD ?? "admin12345";
const demoPw = process.env.SEED_DEMO_PASSWORD ?? "demo12345";

test("API admin menolak pembeli, penjual, dan pengunjung", async ({ browser, request }) => {
  expect((await request.get("/api/admin/verifications")).status()).toBe(401);
  for (const [email, pw] of [["bima@kampus.ac.id", demoPw], ["sari@kampus.ac.id", demoPw]]) {
    const p = await (await browser.newContext()).newPage();
    await login(p, email, pw);
    expect((await p.request.get("/api/admin/verifications")).status()).toBe(403);
    expect((await p.request.patch("/api/admin/promotion-settings", { data: { totalSlots: 1, smallSellerSharePercent: 1 } })).status()).toBe(403);
    expect((await p.request.post("/api/admin/communities", { data: { name: "x", location: "y", emailDomains: [] } })).status()).toBe(403);
  }
});

test("admin menyetujui verifikasi penjual lewat UI", async ({ browser }) => {
  test.setTimeout(120_000);
  const seller = await (await browser.newContext()).newPage();
  await login(seller, "andi@gmail.com", demoPw);
  // PNG 1×1 yang sah; isi KTP tidak diperiksa mesin, hanya admin.
  const png = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGP4z8DwHwAFAAH/iZk9HQAAAABJRU5ErkJggg==", "base64");
  const sub = await seller.request.post("/api/verifications", { multipart: { file: { name: "ktp.png", mimeType: "image/png", buffer: png } } });
  test.skip(!sub.ok(), "Andi sudah mengajukan/terverifikasi pada basis data ini");

  const a = await (await browser.newContext()).newPage();
  await login(a, "admin@belio.test", adminPw);
  await a.goto("/admin/verifications");
  await expect(a.getByRole("heading", { name: "Verifikasi dan moderasi" })).toBeVisible(slow);
  await a.getByLabel("Email penjual").fill("andi@");
  await a.getByRole("button", { name: "Saring" }).click();
  await expect(a.getByRole("img", { name: /Foto KTP Andi/ })).toBeVisible(slow);
  const axe = await new AxeBuilder({ page: a }).withTags(["wcag2a", "wcag2aa"]).analyze();
  expect(axe.violations.map((v) => `${v.id}: ${v.nodes[0]?.html}`)).toEqual([]);
  const [res] = await Promise.all([
    a.waitForResponse((r) => /\/verifications\/[^/]+\/approve$/.test(r.url()), slow),
    a.getByRole("button", { name: /^Setujui/ }).first().click(),
  ]);
  expect(res.status()).toBe(200);
  await expect(a.getByRole("status")).toContainText("Penjual diverifikasi", slow);
  const me = await (await seller.request.get("/api/verifications/me")).json();
  expect(JSON.stringify(me)).toContain("APPROVED");
});

test("admin menolak pengajuan wajib beralasan, dan menurunkan produk", async ({ browser }) => {
  test.setTimeout(120_000);
  const a = await (await browser.newContext()).newPage();
  await login(a, "admin@belio.test", adminPw);
  await a.goto("/admin/verifications");
  await expect(a.getByRole("heading", { name: "Moderasi produk" })).toBeVisible(slow);
  const r = await new AxeBuilder({ page: a }).withTags(["wcag2a", "wcag2aa"]).analyze();
  expect(r.violations.map((v) => `${v.id}: ${v.nodes[0]?.html}`)).toEqual([]);

  const target = a.getByRole("row", { name: /Kasur lipat/ });
  test.skip((await target.count()) === 0, "Kasur lipat sudah diturunkan pada basis data ini");
  await target.getByRole("button", { name: /Turunkan/ }).click();
  const dlg = a.getByRole("dialog");
  await expect(dlg).toBeVisible();
  await dlg.getByRole("button", { name: "Turunkan", exact: true }).click(); // tanpa alasan: tidak ada permintaan, dialog tetap
  await expect(dlg).toBeVisible();
  await dlg.getByLabel("Alasan").fill("Melanggar aturan komunitas");
  const [res] = await Promise.all([
    a.waitForResponse((x) => x.url().includes("/takedown"), slow),
    dlg.getByRole("button", { name: "Turunkan", exact: true }).click(),
  ]);
  expect(res.status()).toBe(200);
  await a.goto("/catalog");
  await expect(a.getByRole("link", { name: "Kasur lipat" })).toHaveCount(0);
});

test("admin membuat komunitas (nama ganda ditolak) dan mengatur slot promosi", async ({ browser }) => {
  test.setTimeout(120_000);
  const a = await (await browser.newContext()).newPage();
  await login(a, "admin@belio.test", adminPw);
  await a.goto("/admin/verifications");
  const name = `Komunitas Uji ${Date.now()}`;
  const form = a.getByRole("region", { name: "Buat komunitas" });
  await form.getByLabel("Nama").fill(name);
  await form.getByLabel("Lokasi").fill("Surabaya");
  await form.getByRole("button", { name: "Buat" }).click();
  await expect(a.getByRole("status")).toContainText("Komunitas dibuat", slow);
  await form.getByLabel("Nama").fill(name);
  await form.getByLabel("Lokasi").fill("Surabaya");
  await form.getByRole("button", { name: "Buat" }).click();
  await expect(a.locator(".toast.bad")).toContainText("Nama atau domain sudah dipakai", slow);

  await a.goto("/admin");
  await expect(a.getByRole("heading", { name: "Slot promosi" })).toBeVisible(slow);
  await a.getByLabel("Porsi penjual kecil (%)").fill("40");
  await a.getByRole("button", { name: "Simpan" }).click();
  await expect(a.getByRole("status")).toContainText("Pengaturan promosi disimpan", slow);
  // Di UI nilai di luar rentang dihentikan validasi bawaan peramban; server tetap menolaknya sendiri.
  await a.getByLabel("Porsi penjual kecil (%)").fill("150");
  expect(await a.getByLabel("Porsi penjual kecil (%)").evaluate((el: HTMLInputElement) => el.validity.rangeOverflow)).toBe(true);
  const bad = await a.request.patch("/api/admin/promotion-settings", { data: { totalSlots: 10, smallSellerSharePercent: 150 } });
  expect(bad.status()).toBeGreaterThanOrEqual(400);
  expect(bad.status()).toBeLessThan(500);
  await a.getByLabel("Dari").fill("2030-01-02");
  await a.getByLabel("Sampai").fill("2030-01-01");
  await expect(a.getByText("Tanggal mulai harus sebelum tanggal akhir.")).toBeVisible();
});

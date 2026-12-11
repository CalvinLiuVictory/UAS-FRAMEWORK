import AxeBuilder from "@axe-core/playwright";
import { expect, type Page, test } from "@playwright/test";

// Butuh data dari `npm run db:seed` (akun demo) dan basis data kosong dari pesanan sebelumnya.
async function login(page: Page, email: string, password: string) {
  await page.goto("/login");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Masuk" }).click();
  await page.waitForURL((u) => !u.pathname.startsWith("/login"));
}
async function noA11yViolations(page: Page) {
  const r = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa"]).analyze();
  expect(r.violations.map((v) => `${v.id}: ${v.nodes[0]?.html}`)).toEqual([]);
}

test("beranda dan katalog tampil dan aksesibel untuk pengunjung", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1, name: "Belanja di komunitas kampus" })).toBeVisible();
  await noA11yViolations(page);
  await page.goto("/catalog");
  await expect(page.getByRole("link", { name: "Lampu belajar LED" })).toBeVisible();
  await noA11yViolations(page);
});

test("halaman terlindung mengarahkan ke login, dan peran salah ke beranda", async ({ page }) => {
  await page.goto("/cart");
  await expect(page).toHaveURL(/\/login\?next=%2Fcart/);
  await login(page, "bima@kampus.ac.id", "demo12345");
  await page.goto("/seller");
  await expect(page).toHaveURL(/denied=1/);
});

test("perjalanan pembeli: tambah ke keranjang, checkout titik temu, lihat pesanan", async ({ page }) => {
  await login(page, "bima@kampus.ac.id", "demo12345");
  await page.goto("/catalog?verified=true");
  await page.getByRole("link", { name: "Lampu belajar LED" }).first().click();
  await page.getByRole("button", { name: "Tambah ke keranjang" }).click();
  await expect(page.getByRole("status")).toContainText("Ditambahkan");
  await page.goto("/cart");
  await page.getByRole("link", { name: "Lanjut ke checkout" }).click();
  await expect(page.getByText("Titik temu COD: Gerbang utama kampus")).toBeVisible();
  await expect(page.getByText("Total bayar")).toBeVisible();
  await noA11yViolations(page);
  await page.getByRole("button", { name: "Buat pesanan" }).click();
  await expect(page.getByRole("heading", { name: "Pesanan dibuat" })).toBeVisible();
  await page.goto("/orders");
  await expect(page.locator(".badge", { hasText: "Menunggu" }).first()).toBeVisible();
});

test("penjual dan admin melihat dashboard sesuai peran", async ({ browser }) => {
  const s = await (await browser.newContext()).newPage();
  await login(s, "sari@kampus.ac.id", "demo12345");
  await expect(s.getByRole("heading", { name: "Dashboard penjual" })).toBeVisible();
  await noA11yViolations(s);
  const a = await (await browser.newContext()).newPage();
  await login(a, "admin@belio.test", "admin12345");
  await expect(a.getByRole("heading", { name: "Laporan admin" })).toBeVisible();
  await noA11yViolations(a);
});

test("login gagal menampilkan pesan error", async ({ page }) => {
  await page.goto("/login");
  await page.getByLabel("Email").fill("bima@kampus.ac.id");
  await page.getByLabel("Password").fill("salah-salah");
  await page.getByRole("button", { name: "Masuk" }).click();
  await expect(page.locator(".banner.bad")).toContainText("salah");
});

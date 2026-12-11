import "dotenv/config";
import { makeClient } from "../src/lib/db";
import { prismaStores } from "../src/persistence/prisma";
import { createApp } from "../src/syncs/app";

/** Data demo. Aman dijalankan ulang: berhenti bila komunitas demo sudah ada. */
async function main() {
  const db = makeClient();
  const app = createApp({ stores: prismaStores(db) });
  const { concepts: c } = app;

  if ((await db.community.count({ where: { name: "Kampus Demo" } })) > 0) { console.log("seed: sudah ada, dilewati"); return db.$disconnect(); }

  const comm = await c.community.create("Kampus Demo", "Jakarta");
  await c.community.addDomain(comm, "kampus.ac.id");
  await c.order.addHandoverPoint("Gerbang utama kampus", "Depan pos satpam", comm);
  await c.order.addHandoverPoint("Kantin pusat", "Dekat meja informasi", comm);

  await c.authentication.createAdmin("Admin Beli-O", "admin@belio.test", process.env.SEED_ADMIN_PASSWORD ?? "admin12345");
  const pw = process.env.SEED_DEMO_PASSWORD ?? "demo12345";
  async function user(name: string, email: string, role: "BUYER" | "SELLER") {
    const r = await c.authentication.register(name, email, pw, role);
    await c.authentication.verifyEmail(r.verificationToken);
    return r.user;
  }
  await user("Bima Pembeli", "bima@kampus.ac.id", "BUYER");
  const sari = await user("Sari Penjual", "sari@kampus.ac.id", "SELLER");
  const andi = await user("Andi Penjual", "andi@gmail.com", "SELLER");

  // Migrasi sudah memasukkan kategori; tambah hanya yang belum ada (nama harus unik).
  const known = new Map((await c.product.listCategories()).map((k) => [k.name, k.id]));
  const cat = async (name: string) => known.get(name) ?? c.product.addCategory(name);
  for (const name of ["Makanan & Minuman", "Kecantikan & Kesehatan", "Hobi & Olahraga", "Jasa", "Lainnya"]) await cat(name);
  const cats = { elek: await cat("Elektronik"), buku: await cat("Buku & Alat Tulis"), fesyen: await cat("Fesyen"), kos: await cat("Perlengkapan Kos") };
  const p = (seller: string, title: string, price: number, stock: number, cat: string, description = "") =>
    c.product.create(seller, { title, description, priceIdr: price, stock, imageUrl: "", categoryIds: [cat] });
  const lamp = await p(sari, "Lampu belajar LED", 65000, 6, cats.elek, "Lampu meja LED, 3 tingkat cahaya, hemat daya.");
  await p(sari, "Kalkulator ilmiah", 120000, 3, cats.elek, "Kondisi mulus, baterai baru.");
  await p(sari, "Buku Kalkulus Jilid 1", 45000, 4, cats.buku, "Edisi terbaru, bersih tanpa coretan.");
  await p(sari, "Rak buku lipat", 90000, 0, cats.kos);
  await p(andi, "Jaket almamater", 150000, 5, cats.fesyen, "Ukuran L, jarang dipakai.");
  await p(andi, "Kipas angin mini", 55000, 8, cats.elek);
  await p(andi, "Kasur lipat", 210000, 2, cats.kos);
  await p(andi, "Buku Algoritma dan Struktur Data", 60000, 5, cats.buku);

  await c.sellerVerification.approve(await c.sellerVerification.submit(sari, "https://contoh.test/kartu-sari.jpg"), "seed");
  await c.promotion.apply(sari, lamp, 14, true);
  console.log(`seed selesai. Akun: admin@belio.test, bima@kampus.ac.id, sari@kampus.ac.id, andi@gmail.com. Kata sandi: ${process.env.SEED_ADMIN_PASSWORD ? "dari SEED_ADMIN_PASSWORD (admin)" : "admin12345 (admin)"} dan ${process.env.SEED_DEMO_PASSWORD ? "dari SEED_DEMO_PASSWORD (lainnya)" : "demo12345 (lainnya)"}`);
  await db.$disconnect();
}
main().catch((e) => { console.error(e); process.exit(1); });

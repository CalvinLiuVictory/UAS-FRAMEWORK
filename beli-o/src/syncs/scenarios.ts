import { describe, expect, it } from "vitest";
import type { createApp } from "./app";

type App = ReturnType<typeof createApp>;

/** Skenario sync yang sama dijalankan di atas penyimpanan memori dan Prisma. */
export function runSyncScenarios(label: string, makeApp: () => Promise<App>) {
describe(label, () => {
const rej = (p: Promise<unknown>, code: string) => expect(p).rejects.toMatchObject({ code });
const PW = "rahasia123";

async function world() {
  const app = await makeApp();
  const { concepts: c, requests: r } = app;
  const comm = await c.community.create("Kampus A", "Jakarta");
  await c.community.addDomain(comm, "kampus.ac.id");
  await c.order.addHandoverPoint("Gerbang", "", comm);
  const cat = await c.product.addCategory("Elektronik");

  async function signup(name: string, email: string, role: "BUYER" | "SELLER") {
    const reg = await c.authentication.register(name, email, PW, role);
    await c.authentication.verifyEmail(reg.verificationToken);
    return { id: reg.user, session: await c.authentication.login(email, PW) };
  }
  const buyer = await signup("Bima", "bima@kampus.ac.id", "BUYER");
  const seller = await signup("Sari", "sari@kampus.ac.id", "SELLER");
  const outsider = await signup("Out", "out@gmail.com", "SELLER");
  const adminId = await c.authentication.createAdmin("Admin", "admin@x.id", PW);
  void adminId;
  const admin = { id: adminId, session: await c.authentication.login("admin@x.id", PW) };
  const lamp = await c.product.create(seller.id, { title: "Lampu", description: "", priceIdr: 50000, stock: 5, imageUrl: "", categoryIds: [cat] });
  const other = await c.product.create(outsider.id, { title: "Kipas", description: "", priceIdr: 30000, stock: 5, imageUrl: "", categoryIds: [] });
  return { app, c, r, comm, cat, buyer, seller, outsider, admin, lamp, other };
}

describe("cascade registrasi (S1, S2)", () => {
  it("membuat preferensi dan menggabungkan ke komunitas hanya untuk email kampus", async () => {
    const { c, buyer, outsider, comm } = await world();
    expect((await c.preference.get(buyer.id)).personalizationEnabled).toBe(false);
    expect(await c.community.members(comm)).toEqual([buyer.id, (await c.community.members(comm))[1]]);
    expect(await c.community.communityOf(outsider.id)).toEqual([]);
  });
});

describe("katalog (S3, S4, S5)", () => {
  it("filter komunitas, terverifikasi, gabungan, dan label promosi", async () => {
    const { c, r, buyer, seller, lamp, admin } = await world();
    const all = await r.browseCatalog({ page: 1, pageSize: 10 });
    expect(all.products.length).toBe(2);
    const mine = await r.browseCatalog({ session: buyer.session, communityOnly: true, page: 1, pageSize: 10 });
    expect(mine.products.map((p) => p.id)).toEqual([lamp]);
    await rej(r.browseCatalog({ communityOnly: true, page: 1, pageSize: 10 }), "UNAUTHENTICATED");
    expect((await r.browseCatalog({ verifiedOnly: true, page: 1, pageSize: 10 })).products).toEqual([]);
    const v = await c.sellerVerification.submit(seller.id, "http://bukti");
    await r.approveVerification(admin.session, v);
    const ver = await r.browseCatalog({ verifiedOnly: true, page: 1, pageSize: 10 });
    expect(ver.products.map((p) => p.id)).toEqual([lamp]);
    const both = await r.browseCatalog({ session: buyer.session, communityOnly: true, verifiedOnly: true, page: 1, pageSize: 10 });
    expect(both.products.length).toBe(1);
    await r.applyPromotion(seller.session, lamp, 3);
    expect((await r.browseCatalog({ page: 1, pageSize: 10 })).promotedIds).toEqual([lamp]);
  });
});

describe("keranjang dan checkout (S6 sampai S13)", () => {
  it("hanya BUYER yang menambah, stok dicek, satu pesanan per penjual, stok turun, keranjang terhapus", async () => {
    const { c, r, buyer, seller, lamp, other } = await world();
    await rej(r.addToCart(seller.session, lamp, 1), "FORBIDDEN");
    await rej(r.addToCart("bukan-sesi", lamp, 1), "UNAUTHENTICATED");
    await rej(r.addToCart(buyer.session, lamp, 99), "CONFLICT");
    await r.addToCart(buyer.session, lamp, 2);
    await r.addToCart(buyer.session, other, 1);

    const quote = await r.getQuote(buyer.session, "ADDRESS");
    expect(quote.length).toBe(2);
    expect(quote.find((q) => q.seller === seller.id)).toMatchObject({ subtotalIdr: 100000, serviceFeeIdr: 1250, deliveryFeeIdr: 10000, totalIdr: 111250 });
    const points = await r.listMeetingPoints(buyer.session);
    expect(points.length).toBe(1);

    const ids = await r.placeOrder({ session: buyer.session, handoverType: "MEETING_POINT", handoverPointId: points[0].id, paymentMethod: "COD" });
    expect(ids.length).toBe(2);
    expect((await c.product.get(lamp)).stock).toBe(3);
    expect(await c.cart.summary(buyer.id)).toEqual([]);
    const mine = await c.order.list(buyer.id);
    expect(mine.every((o) => o.deliveryFeeIdr === 0)).toBe(true);

    // pembatalan mengembalikan stok (S13)
    const lampOrder = mine.find((o) => o.seller === seller.id)!;
    await c.order.cancel(lampOrder.id, buyer.id);
    expect((await c.product.get(lamp)).stock).toBe(5);
    await rej(r.getQuote(buyer.session, "ADDRESS"), "INVALID"); // keranjang kosong
  });
  it("menolak checkout bila stok berubah atau produk tidak aktif", async () => {
    const { c, r, buyer, seller, lamp } = await world();
    await r.addToCart(buyer.session, lamp, 2);
    await c.product.reduceStock(lamp, 4);
    await rej(r.placeOrder({ session: buyer.session, handoverType: "ADDRESS", address: "jl", paymentMethod: "COD" }), "CONFLICT");
    await c.product.archive(lamp, seller.id);
    await rej(r.getQuote(buyer.session, "ADDRESS"), "CONFLICT");
  });
});

describe("review (S14)", () => {
  it("hanya setelah pesanan diterima", async () => {
    const { c, r, buyer, seller, lamp } = await world();
    await r.addToCart(buyer.session, lamp, 1);
    const [orderId] = await r.placeOrder({ session: buyer.session, handoverType: "ADDRESS", address: "jl", paymentMethod: "COD" });
    const item = (await c.order.get(orderId)).items[0].id;
    await rej(r.addReview(buyer.session, item, lamp, 5, "bagus"), "FORBIDDEN");
    await c.order.accept(orderId, seller.id); await c.order.markReady(orderId, seller.id); await c.order.markReceived(orderId, buyer.id);
    expect(await r.addReview(buyer.session, item, lamp, 5, "bagus")).toBeTruthy();
    expect((await c.review.list(lamp)).length).toBe(1);
  });
});

describe("akses produk dan promosi (S15, S16, S19, S20, S21)", () => {
  it("peran dan kepemilikan diperiksa, takedown mengakhiri promosi", async () => {
    const { c, r, buyer, seller, outsider, admin, lamp } = await world();
    const input = { title: "Lampu 2", description: "", priceIdr: 60000, stock: 3, imageUrl: "", categoryIds: [] };
    await rej(r.updateProduct(buyer.session, lamp, input), "FORBIDDEN");
    await rej(r.updateProduct(outsider.session, lamp, input), "FORBIDDEN");
    await r.updateProduct(seller.session, lamp, input);
    await r.archiveProduct(seller.session, lamp);
    await rej(r.applyPromotion(seller.session, lamp, 3), "FORBIDDEN");
    await r.unarchiveProduct(seller.session, lamp);
    await rej(r.applyPromotion(buyer.session, lamp, 3), "FORBIDDEN");
    await rej(r.applyPromotion(outsider.session, lamp, 3), "FORBIDDEN");
    await r.applyPromotion(seller.session, lamp, 3);
    expect(await c.promotion.isPromoted(lamp)).toBe(true);
    await rej(r.takeDownProduct(seller.session, lamp, "x"), "FORBIDDEN");
    await r.takeDownProduct(admin.session, lamp, "melanggar");
    expect(await c.promotion.isPromoted(lamp)).toBe(false);
  });
  it("pengaturan promosi dan ringkasan hanya untuk admin", async () => {
    const { c, r, buyer, admin } = await world();
    await rej(r.setSmallSellerShare(buyer.session, 20), "FORBIDDEN");
    await rej(r.setTotalSlots(buyer.session, 5), "FORBIDDEN");
    await rej(r.orderSummary(buyer.session, new Date(0), new Date()), "FORBIDDEN");
    await r.setSmallSellerShare(admin.session, 20);
    await r.setTotalSlots(admin.session, 5);
    expect(await c.promotion.getSetting()).toMatchObject({ totalSlots: 5, smallSellerSharePercent: 20 });
    expect(await r.orderSummary(admin.session, new Date(0), new Date(Date.now() + 1000))).toEqual({ orderCount: 0, totalIdr: 0, activeSellers: 0 });
  });
  it("penolakan verifikasi hanya oleh admin", async () => {
    const { c, r, seller, buyer, admin } = await world();
    const v = await c.sellerVerification.submit(seller.id, "http://bukti");
    await rej(r.rejectVerification(buyer.session, v, "x"), "FORBIDDEN");
    await rej(r.approveVerification(buyer.session, v), "FORBIDDEN");
    await r.rejectVerification(admin.session, v, "buram");
    expect(await c.sellerVerification.status(seller.id)).toBe("REJECTED");
  });
});

describe("dokumen verifikasi (S38) dan daftar admin", () => {
  it("daftar menyertakan nama dan email, bisa disaring email, dan KTP ikut terhapus bersama akun", async () => {
    const { c, r, seller } = await world();
    const doc = await c.sellerVerification.uploadDocument(seller.id, "image/png", new Uint8Array([1, 2, 3]));
    await c.sellerVerification.submit(seller.id, `/api/verifications/documents/${doc}`);
    expect(Array.from((await c.sellerVerification.document(doc)).data)).toEqual([1, 2, 3]);

    const [row] = await r.listVerifications(undefined, "SARI@KAMPUS");
    expect(row).toMatchObject({ seller: seller.id, sellerName: "Sari", sellerEmail: "sari@kampus.ac.id" });
    expect(await r.listVerifications("PENDING", "tidak-ada")).toEqual([]);
    expect(await r.listVerifications("APPROVED")).toEqual([]);

    await r.deleteAccount(seller.session, PW);
    await rej(c.sellerVerification.document(doc), "NOT_FOUND");
    expect(await r.listVerifications()).toEqual([]);
  });
});

describe("rekomendasi (S22)", () => {
  it("kosong tanpa persetujuan, terisi dengan persetujuan", async () => {
    const { c, r, buyer, seller, lamp, cat } = await world();
    await r.addToCart(buyer.session, lamp, 1);
    const [orderId] = await r.placeOrder({ session: buyer.session, handoverType: "ADDRESS", address: "jl", paymentMethod: "COD" });
    await c.product.create(seller.id, { title: "Stopkontak", description: "", priceIdr: 10000, stock: 2, imageUrl: "", categoryIds: [cat] });
    expect(orderId).toBeTruthy();
    expect(await r.getRecommendations(buyer.session)).toEqual([]);
    await c.preference.setPersonalization(buyer.id, true);
    expect((await r.getRecommendations(buyer.session)).length).toBe(2);
  });
  it("kosong bila belum ada riwayat", async () => {
    const { c, r, buyer } = await world();
    await c.preference.setPersonalization(buyer.id, true);
    expect(await r.getRecommendations(buyer.session)).toEqual([]);
  });
});

describe("hapus akun (S23 sampai S28)", () => {
  it("ditolak saat ada pesanan terbuka, lalu membersihkan data", async () => {
    const { c, r, buyer, seller, lamp, comm } = await world();
    await r.addToCart(buyer.session, lamp, 1);
    const [orderId] = await r.placeOrder({ session: buyer.session, handoverType: "ADDRESS", address: "jl rahasia", note: "n", paymentMethod: "COD" });
    await rej(r.deleteAccount(buyer.session, PW), "CONFLICT");
    await c.order.cancel(orderId, buyer.id);
    await rej(r.deleteAccount(buyer.session, "salah-salah"), "UNAUTHENTICATED");
    await r.deleteAccount(buyer.session, PW);
    await rej(c.preference.get(buyer.id), "NOT_FOUND");
    await rej(c.cart.summary(buyer.id), "NOT_FOUND");
    expect(await c.community.members(comm)).not.toContain(buyer.id);
    expect((await c.order.get(orderId)).address).toBe("");
    await rej(c.authentication.getUser(buyer.session), "UNAUTHENTICATED");
    void seller;
  });
});

});
}

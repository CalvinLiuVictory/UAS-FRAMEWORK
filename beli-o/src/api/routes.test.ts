import { beforeEach, describe, expect, it } from "vitest";
import { createApp } from "@/syncs/app";
import { handle, resetRateLimits, type Runtime } from "./core";
import { R } from "./routes";

type RouteName = keyof typeof R;
const PW = "rahasia123";
const PNG = new Uint8Array([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0, 0, 0, 0]);
function ktp(bytes: Uint8Array<ArrayBuffer> = PNG, type = "image/png") {
  const f = new FormData();
  f.set("file", new File([bytes], "ktp", { type }));
  return f;
}

function setup() {
  const app = createApp();
  const mails: Record<string, string> = {};
  const rt: Runtime = {
    app: () => app,
    atomic: (fn) => fn(app),
    session: async (req) => req.headers.get("authorization")?.replace("Bearer ", "") || undefined,
    sendVerificationEmail: async (email, token) => { mails[email] = token; },
    cronSecret: "rahasia-cron",
  };
  async function call(name: RouteName, o: { method?: string; body?: unknown; query?: Record<string, string | number>; params?: Record<string, string>; session?: string; headers?: Record<string, string> } = {}) {
    const url = new URL(`http://test.local/api/${name}`);
    for (const [k, v] of Object.entries(o.query ?? {})) url.searchParams.set(k, String(v));
    const form = o.body instanceof FormData ? o.body : undefined; // multipart: content-type diisi Request sendiri
    const headers: Record<string, string> = { ...(form ? {} : { "content-type": "application/json" }), ...(o.headers ?? {}) };
    if (o.session) headers.authorization = `Bearer ${o.session}`;
    const res = await handle(rt, R[name], new Request(url, { method: o.method ?? "GET", headers, body: form ?? (o.body === undefined ? undefined : JSON.stringify(o.body)) }), o.params);
    const text = res.headers.get("content-type")?.startsWith("image/") ? "" : await res.text();
    return { status: res.status, json: text ? JSON.parse(text) : undefined, res };
  }
  async function signup(name: string, email: string, role: "BUYER" | "SELLER") {
    const r = await call("register", { method: "POST", body: { name, email, password: PW, role } });
    expect(r.status).toBe(201);
    const v = await call("verifyEmail", { query: { token: mails[email] } });
    expect(v.status).toBe(302);
    const session = await app.concepts.authentication.login(email, PW);
    return { id: r.json.data.user as string, session };
  }
  return { app, call, signup, mails };
}

describe("API: perjalanan lengkap B9", () => {
  beforeEach(resetRateLimits);

  it("menjalankan 47 rute dari register sampai hapus akun", async () => {
    const { app, call, signup, mails } = setup();
    const c = app.concepts;
    const adminId = await c.authentication.createAdmin("Admin", "admin@x.id", PW);
    const admin = { id: adminId, session: await c.authentication.login("admin@x.id", PW) };

    // Komunitas dan titik temu (48, 29, 30)
    const comm = (await call("createCommunity", { method: "POST", session: admin.session, body: { name: "Kampus A", location: "Jakarta", emailDomains: ["kampus.ac.id"] } })).json.data.id;
    const point = (await call("addHandoverPoint", { method: "POST", session: admin.session, body: { name: "Gerbang", communityId: comm } })).json.data.id;
    expect((await call("setHandoverPointActive", { method: "PATCH", session: admin.session, params: { id: point }, body: { isActive: true } })).status).toBe(200);

    const buyer = await signup("Bima", "bima@kampus.ac.id", "BUYER");
    const seller = await signup("Sari", "sari@kampus.ac.id", "SELLER");
    expect((await call("myCommunities", { session: buyer.session })).json.data.length).toBe(1); // 46

    // Verifikasi penjual (41, 42, 43, 44)
    const ver = (await call("submitVerification", { method: "POST", session: seller.session, body: ktp() })).json.data.id;
    expect((await call("myVerification", { session: seller.session })).json.data.status).toBe("PENDING");
    expect((await call("listVerifications", { session: admin.session, query: { status: "PENDING" } })).json.data.length).toBe(1);
    expect((await call("approveVerification", { method: "POST", session: admin.session, params: { id: ver } })).status).toBe(200);
    expect((await call("myVerification", { session: seller.session })).json.data.status).toBe("APPROVED");

    // Produk (8, 14, 9, 10, 11, 12, 7, 6)
    const cat = await c.product.addCategory("Elektronik");
    expect((await call("listCategories")).json.data.length).toBe(1);
    const body = { title: "Lampu", description: "belajar", priceIdr: 50000, stock: 5, imageUrl: "", categoryIds: [cat] };
    const lamp = (await call("createProduct", { method: "POST", session: seller.session, body })).json.data.id;
    expect((await call("updateProduct", { method: "PATCH", session: seller.session, params: { id: lamp }, body: { ...body, title: "Lampu LED" } })).status).toBe(200);
    expect((await call("archiveProduct", { method: "POST", session: seller.session, params: { id: lamp } })).status).toBe(200);
    expect((await call("listSellerProducts", { session: seller.session, query: { status: "ARCHIVED" } })).json.data.length).toBe(1);
    expect((await call("unarchiveProduct", { method: "POST", session: seller.session, params: { id: lamp } })).status).toBe(200);
    expect((await call("getProduct", { params: { id: lamp } })).json.data.title).toBe("Lampu LED");
    const list = await call("listProducts", { query: { q: "lampu", minPriceIdr: 1000, maxPriceIdr: 90000, verified: "true" } });
    expect(list.json.data.items.length).toBe(1);
    expect((await call("listProducts", { session: buyer.session, query: { community: "true" } })).json.data.items.length).toBe(1);

    // Keranjang (16, 15, 17, 18, 19)
    expect((await call("getCart", { session: buyer.session })).json.data.items).toEqual([]);
    expect((await call("addToCart", { method: "POST", session: buyer.session, body: { itemId: lamp, quantity: 1 } })).status).toBe(201);
    const line = (await call("getCart", { session: buyer.session })).json.data.items[0];
    expect((await call("updateCartItem", { method: "PATCH", session: buyer.session, params: { id: line.id }, body: { quantity: 3 } })).status).toBe(200);
    expect((await call("removeCartItem", { method: "DELETE", session: buyer.session, params: { id: line.id } })).status).toBe(204);
    await call("addToCart", { method: "POST", session: buyer.session, body: { itemId: lamp, quantity: 1 } });
    expect((await call("clearCart", { method: "DELETE", session: buyer.session })).status).toBe(204);
    await call("addToCart", { method: "POST", session: buyer.session, body: { itemId: lamp, quantity: 2 } });

    // Checkout (20, 28, 21)
    const q = await call("quote", { method: "POST", session: buyer.session, body: { handoverType: "MEETING_POINT" } });
    expect(q.json.data[0]).toMatchObject({ subtotalIdr: 100000, serviceFeeIdr: 1250, deliveryFeeIdr: 0, totalIdr: 101250 });
    const pts = (await call("listHandoverPoints", { session: buyer.session })).json.data;
    expect(pts.length).toBe(1);
    const placed = await call("placeOrder", { method: "POST", session: buyer.session, body: { handoverType: "MEETING_POINT", handoverPointId: pts[0].id, paymentMethod: "COD" } });
    expect(placed.status).toBe(201);
    const orderId = placed.json.data.orderIds[0];
    expect((await c.product.get(lamp)).stock).toBe(3);

    // Pesanan (22, 23, 24, 25, 26)
    expect((await call("listOrders", { session: buyer.session, query: { status: "PENDING" } })).json.data.total).toBe(1);
    const detail = await call("getOrder", { session: seller.session, params: { id: orderId } });
    expect(detail.json.data.items.length).toBe(1);
    await call("acceptOrder", { method: "POST", session: seller.session, params: { id: orderId } });
    await call("markReady", { method: "POST", session: seller.session, params: { id: orderId } });
    expect((await call("markReceived", { method: "POST", session: buyer.session, params: { id: orderId } })).status).toBe(200);

    // Review (32, 31, 33)
    const itemId = detail.json.data.items[0].id;
    const rev = await call("addReview", { method: "POST", session: buyer.session, body: { orderItemId: itemId, productId: lamp, rating: 5, comment: "bagus" } });
    expect(rev.status).toBe(201);
    expect((await call("listReviews", { params: { id: lamp } })).json.data.length).toBe(1);
    expect((await call("removeReview", { method: "DELETE", session: admin.session, params: { id: rev.json.data.id } })).status).toBe(204);

    // Promosi (36, 34, 35, 37)
    expect((await call("promotionSettings", { method: "PATCH", session: admin.session, body: { smallSellerSharePercent: 40, totalSlots: 8 } })).json.data).toMatchObject({ totalSlots: 8, smallSellerSharePercent: 40 });
    const promo = (await call("applyPromotion", { method: "POST", session: seller.session, body: { listingId: lamp, durationDays: 3 } })).json.data.id;
    expect((await call("listProducts", {})).json.data.items[0].promoted).toBe(true);
    expect((await call("listProducts", {})).json.data.items[0].verified).toBe(true);
    expect((await call("listPromotions", { session: seller.session })).json.data.items.length).toBe(1); // 50
    expect((await call("getPromotionSettings", { session: admin.session })).json.data.totalSlots).toBe(8); // 51
    expect((await call("cancelPromotion", { method: "DELETE", session: seller.session, params: { id: promo } })).status).toBe(200);
    expect((await call("expirePromotions", { method: "POST", headers: { "x-cron-secret": "rahasia-cron" } })).json.data).toEqual({ expired: 0 });
    expect((await call("expirePromotions", { method: "GET", headers: { authorization: "Bearer rahasia-cron" } })).json.data).toEqual({ expired: 0 });

    // Preferensi dan rekomendasi (38, 39, 40)
    expect((await call("getPreference", { session: buyer.session })).json.data.personalizationEnabled).toBe(false);
    expect((await call("recommendations", { session: buyer.session })).json.data).toEqual([]);
    expect((await call("patchPreference", { method: "PATCH", session: buyer.session, body: { personalizationEnabled: true, promoNotificationFrequency: "WEEKLY" } })).json.data).toMatchObject({ personalizationEnabled: true, promoNotificationFrequency: "WEEKLY" });

    // Statistik penjual (55): pendapatan dan rating dari pesanan selesai dan review (S30)
    await call("addReview", { method: "POST", session: buyer.session, body: { orderItemId: itemId, productId: lamp, rating: 4, comment: "ok" } });
    const stats = await call("sellerStats", { session: seller.session });
    expect(stats.json.data).toMatchObject({ completedOrders: 1, earnedIdr: 100000, rating: { avg: 4, count: 1 } });
    expect(stats.json.data.products[0].rating).toEqual({ avg: 4, count: 1 });
    expect((await call("sellerStats", { session: buyer.session })).status).toBe(403);
    // Ulasan dan balasan penjual (56, 57, S31, S32)
    const revs = await call("sellerReviews", { session: seller.session });
    expect(revs.json.data).toHaveLength(1);
    const rid = revs.json.data[0].id;
    expect((await call("sellerReviews", { session: buyer.session })).status).toBe(403);
    expect((await call("replyToReview", { method: "POST", session: buyer.session, params: { id: rid }, body: { text: "hai" } })).status).toBe(403);
    expect((await call("replyToReview", { method: "POST", session: seller.session, params: { id: rid }, body: { text: "  " } })).status).toBe(400);
    expect((await call("replyToReview", { method: "POST", session: seller.session, params: { id: rid }, body: { text: "Terima kasih!" } })).status).toBe(204);
    expect((await call("listReviews", { params: { id: lamp } })).json.data[0].reply).toBe("Terima kasih!");
    expect((await call("listProducts", {})).json.data.items[0].rating).toEqual({ avg: 4, count: 1 });
    // Akun (52, 53, 54)
    expect((await call("getAccount", { session: buyer.session })).json.data).toMatchObject({ name: "Bima", role: "BUYER" });
    expect((await call("updateAccount", { method: "PATCH", session: buyer.session, body: { name: "Bima Baru" } })).json.data.name).toBe("Bima Baru");
    expect((await call("changePassword", { method: "POST", session: buyer.session, body: { currentPassword: "salah-salah", newPassword: "passwordbaru1" } })).status).toBe(401);
    expect((await call("changePassword", { method: "POST", session: buyer.session, body: { currentPassword: PW, newPassword: "passwordbaru1" } })).status).toBe(204);
    expect((await call("changePassword", { method: "POST", session: buyer.session, body: { currentPassword: "passwordbaru1", newPassword: "pendek" } })).status).toBe(400);

    // Laporan (49), pembatalan (27), takedown (13), tolak verifikasi (45)
    const rep = await call("orderReport", { session: admin.session, query: { from: "2020-01-01", to: "2100-01-01" } });
    expect(rep.json.data).toMatchObject({ orderCount: 1, activeSellers: 1 });
    await call("addToCart", { method: "POST", session: buyer.session, body: { itemId: lamp, quantity: 1 } });
    const o2 = (await call("placeOrder", { method: "POST", session: buyer.session, body: { handoverType: "ADDRESS", address: "Jl. Mawar", paymentMethod: "COD" } })).json.data.orderIds[0];
    expect((await call("cancelOrder", { method: "POST", session: buyer.session, params: { id: o2 } })).status).toBe(200);
    expect((await c.product.get(lamp)).stock).toBe(3);
    expect((await call("takeDownProduct", { method: "POST", session: admin.session, params: { id: lamp }, body: { reason: "melanggar" } })).status).toBe(200);
    const v2 = await c.sellerVerification.submit(adminId, "http://x");
    expect((await call("rejectVerification", { method: "POST", session: admin.session, params: { id: v2 }, body: { reason: "buram" } })).status).toBe(200);

    // Keluar komunitas (47) dan hapus akun (5)
    expect((await call("leaveCommunity", { method: "POST", session: buyer.session, params: { id: comm } })).status).toBe(204);
    expect((await call("deleteAccount", { method: "DELETE", session: buyer.session, body: { password: "passwordbaru1" } })).status).toBe(204);
    expect((await call("getPreference", { session: buyer.session })).status).toBe(401);
    void mails;
  });
});

describe("API: validasi, peran, dan format error", () => {
  beforeEach(resetRateLimits);

  it("400 dengan detail Zod dan format error konsisten", async () => {
    const { call } = setup();
    const r = await call("register", { method: "POST", body: { name: "", email: "bukan-email", password: "pendek", role: "ADMIN" } });
    expect(r.status).toBe(400);
    expect(r.json.error.code).toBe("VALIDATION_FAILED");
    expect(r.json.error.details.length).toBeGreaterThanOrEqual(3);
    expect((await call("listProducts", { query: { pageSize: 500 } })).status).toBe(400);
    expect((await call("verifyEmail")).status).toBe(400);
  });
  it("401 tanpa sesi, 403 peran salah, 404 bukan milik sendiri, 409 melanggar requires", async () => {
    const { app, call, signup } = setup();
    const buyer = await signup("B", "b@x.id", "BUYER");
    const seller = await signup("S", "s@x.id", "SELLER");
    const other = await signup("O", "o@x.id", "SELLER");
    expect((await call("getCart")).status).toBe(401);
    expect((await call("getCart", { session: "sesi-palsu" })).status).toBe(401);
    expect((await call("createProduct", { method: "POST", session: buyer.session, body: { title: "A", priceIdr: 1, stock: 1 } })).status).toBe(403);
    expect((await call("orderReport", { session: buyer.session, query: { from: "2020-01-01", to: "2021-01-01" } })).status).toBe(403);
    const p = (await call("createProduct", { method: "POST", session: seller.session, body: { title: "A", priceIdr: 1000, stock: 1 } })).json.data.id;
    expect((await call("updateProduct", { method: "PATCH", session: other.session, params: { id: p }, body: { title: "X", priceIdr: 1, stock: 1 } })).status).toBe(403);
    expect((await call("addToCart", { method: "POST", session: buyer.session, body: { itemId: p, quantity: 5 } })).status).toBe(409);
    expect((await call("getProduct", { params: { id: "tidak-ada" } })).status).toBe(404);
    await app.concepts.cart.addItem(buyer.id, p, 1); // S12 mengosongkan keranjang saat pesanan dibuat
    const o = await app.concepts.order.place(buyer.id, seller.id, [{ item: p, titleSnapshot: "A", unitPriceIdr: 1000, quantity: 1 }], "ADDRESS", undefined, "jl", "", "COD", 0, 0);
    expect((await call("getOrder", { session: other.session, params: { id: o } })).status).toBe(404);
    expect((await call("acceptOrder", { method: "POST", session: other.session, params: { id: o } })).status).toBe(409);
    expect((await call("listProducts", { query: { community: "true" } })).status).toBe(401);
  });
  it("cron menolak tanpa rahasia dan register dibatasi 10 per menit", async () => {
    const { call } = setup();
    expect((await call("expirePromotions", { method: "POST" })).status).toBe(403);
    let last = 0;
    for (let i = 0; i < 11; i++) last = (await call("register", { method: "POST", body: { name: "A", email: `a${i}@x.id`, password: PW, role: "BUYER" } })).status;
    expect(last).toBe(429);
  });
  it("email dipakai memberi 409 dan token salah memberi 400", async () => {
    const { call } = setup();
    const b = { name: "A", email: "a@x.id", password: PW, role: "BUYER" };
    await call("register", { method: "POST", body: b });
    expect((await call("register", { method: "POST", body: b })).status).toBe(409);
    expect((await call("verifyEmail", { query: { token: "salah" } })).status).toBe(400);
  });
  it("foto KTP: hanya gambar asli, hanya admin dan pemilik yang bisa membuka, daftar bisa disaring email", async () => {
    const { app, call, signup } = setup();
    await app.concepts.authentication.createAdmin("Admin", "admin@x.id", PW);
    const admin = await app.concepts.authentication.login("admin@x.id", PW);
    const andi = await signup("Andi", "andi@gmail.com", "SELLER");
    const lain = await signup("Lain", "lain@gmail.com", "SELLER");
    const buyer = await signup("Bima", "bima@kampus.ac.id", "BUYER");
    const submit = (body: unknown) => call("submitVerification", { method: "POST", session: andi.session, body });

    expect((await submit(new FormData())).status).toBe(400);
    expect((await submit(ktp(PNG, "application/pdf"))).status).toBe(400);
    expect((await submit(ktp(new Uint8Array([60, 104, 116, 109, 108, 62, 0, 0, 0, 0, 0, 0])))).status).toBe(400); // HTML menyamar PNG
    expect((await submit({ evidenceUrl: "http://bukti" })).status).toBe(400);
    expect((await call("myVerification", { session: andi.session })).json.data.status).toBe("UNVERIFIED");
    resetRateLimits();
    expect((await submit(ktp())).status).toBe(201);

    const [row] = (await call("listVerifications", { session: admin, query: { email: "ANDI@" } })).json.data;
    expect(row).toMatchObject({ sellerName: "Andi", sellerEmail: "andi@gmail.com", status: "PENDING" });
    expect((await call("listVerifications", { session: admin, query: { email: "lain" } })).json.data).toEqual([]);

    const id = row.evidenceUrl.split("/").at(-1) as string;
    expect(row.evidenceUrl).toBe(`/api/verifications/documents/${id}`);
    const get = (session?: string) => call("verificationDocument", { session, params: { id } });
    for (const s of [admin, andi.session]) {
      const { status, res } = await get(s);
      expect(status).toBe(200);
      expect(res.headers.get("content-type")).toBe("image/png");
      expect(res.headers.get("cache-control")).toBe("private, no-store");
      expect(res.headers.get("x-content-type-options")).toBe("nosniff");
      expect(new Uint8Array(await res.arrayBuffer())).toEqual(PNG);
    }
    expect((await get(lain.session)).status).toBe(404);
    expect((await get(buyer.session)).status).toBe(403);
    expect((await get()).status).toBe(401);
  });

  it("pembayaran QRIS simulasi dan notifikasi (58 sampai 62)", async () => {
    const { app, call, signup } = setup();
    const buyer = await signup("Bima", "bima@kampus.ac.id", "BUYER");
    const seller = await signup("Sari", "sari@kampus.ac.id", "SELLER");
    const p = (await call("createProduct", { method: "POST", session: seller.session, body: { title: "A", priceIdr: 1000, stock: 5 } })).json.data.id;
    await app.concepts.cart.addItem(buyer.id, p, 1);
    const placed = await call("placeOrder", { method: "POST", session: buyer.session, body: { handoverType: "ADDRESS", address: "Jl. Mawar", paymentMethod: "QRIS_SIM" } });
    expect(placed.status).toBe(201);
    const id = placed.json.data.orderIds[0];
    // penjual dapat notifikasi pesanan baru
    const n1 = (await call("listNotifications", { session: seller.session })).json.data;
    expect(n1.unread).toBe(1);
    expect(n1.items[0]).toMatchObject({ kind: "ORDER_PLACED", orderId: id });
    // pembeli melapor bayar, penjual diberi tahu
    expect((await call("confirmPayment", { method: "POST", session: seller.session, params: { id } })).status).toBe(409);
    expect((await call("reportPayment", { method: "POST", session: seller.session, params: { id } })).status).toBe(403);
    expect((await call("reportPayment", { method: "POST", session: buyer.session, params: { id } })).status).toBe(200);
    expect((await call("reportPayment", { method: "POST", session: buyer.session, params: { id } })).status).toBe(409);
    expect((await call("listNotifications", { session: seller.session })).json.data.items[0].kind).toBe("PAYMENT_REPORTED");
    // penjual konfirmasi, pembeli diberi tahu
    expect((await call("confirmPayment", { method: "POST", session: buyer.session, params: { id } })).status).toBe(403);
    expect((await call("confirmPayment", { method: "POST", session: seller.session, params: { id } })).status).toBe(200);
    expect((await call("getOrder", { session: buyer.session, params: { id } })).json.data.paymentStatus).toBe("CONFIRMED");
    await call("acceptOrder", { method: "POST", session: seller.session, params: { id } });
    const nb = (await call("listNotifications", { session: buyer.session })).json.data;
    expect(nb.items.map((x: { kind: string }) => x.kind)).toEqual(["ORDER_ACCEPTED", "PAYMENT_CONFIRMED"]);
    // tandai dibaca
    expect((await call("markNotificationRead", { method: "POST", session: seller.session, params: { id: nb.items[0].id } })).status).toBe(404);
    expect((await call("markNotificationRead", { method: "POST", session: buyer.session, params: { id: nb.items[0].id } })).status).toBe(200);
    expect((await call("listNotifications", { session: buyer.session })).json.data.unread).toBe(1);
    expect((await call("markAllNotificationsRead", { method: "POST", session: buyer.session })).status).toBe(200);
    expect((await call("listNotifications", { session: buyer.session })).json.data.unread).toBe(0);
    expect((await call("listNotifications")).status).toBe(401);
  });
});

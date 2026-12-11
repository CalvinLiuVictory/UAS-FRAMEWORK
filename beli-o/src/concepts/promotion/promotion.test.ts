import { describe, expect, it } from "vitest";
import { createPromotion } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

describe("Promotion", () => {
  const base = new Date("2026-01-01T00:00:00Z");
  it("slot, jatah penjual kecil, batal, kedaluwarsa", async () => {
    let now = base;
    const p = createPromotion({ now: () => now, initial: { totalSlots: 4, smallSellerSharePercent: 50 } });
    await rej(p.apply("s", "l1", 0, true), "INVALID");
    const a = await p.apply("s", "l1", 1, false);
    await p.apply("s", "l2", 1, false);
    await rej(p.apply("s", "l3", 1, false), "CONFLICT"); // 2 slot non-kecil sudah penuh (4 - ceil(2))
    await rej(p.apply("s", "l1", 1, true), "CONFLICT"); // listing sudah aktif
    await p.apply("k", "l3", 1, true);
    await p.apply("k", "l4", 1, true);
    await rej(p.apply("k", "l5", 1, true), "CONFLICT"); // total penuh
    expect(await p.isPromoted("l1")).toBe(true);
    expect((await p.promotedAmong(["l1", "zz"]))).toEqual(["l1"]);
    await rej(p.cancel(a, "lain"), "FORBIDDEN");
    await p.cancel(a, "s");
    await rej(p.cancel(a, "s"), "CONFLICT");
    await rej(p.cancel("nope", "s"), "NOT_FOUND");
    await p.cancelForListing("l2");
    expect(await p.isPromoted("l2")).toBe(false);
    now = new Date(base.getTime() + 2 * 86_400_000);
    expect(await p.isPromoted("l3")).toBe(false);
    await p.expireDue();
    expect((await p.getSetting()).totalSlots).toBe(4);
  });
  it("pengaturan memvalidasi rentang", async () => {
    const p = createPromotion();
    await rej(p.setSmallSellerShare(101), "INVALID");
    await rej(p.setTotalSlots(-1), "INVALID");
    await p.setSmallSellerShare(20); await p.setTotalSlots(3);
    expect(await p.getSetting()).toMatchObject({ totalSlots: 3, smallSellerSharePercent: 20 });
  });
});

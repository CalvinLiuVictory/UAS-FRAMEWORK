import { describe, expect, it } from "vitest";
import { createPromotion } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

const base = new Date("2026-01-01T00:00:00Z");

describe("Promotion (klausa requires dan effects)", () => {
  it("apply/requires_duration_at_least_1_day", async () => {
    const p = createPromotion({ now: () => base });
    await rej(p.apply("s", "l1", 0, true), "INVALID");
    await rej(p.apply("s", "l1", 1.5, true), "INVALID");
  });
  it("apply/requires_listing_not_already_promoted", async () => {
    const p = createPromotion({ now: () => base, initial: { totalSlots: 5, smallSellerSharePercent: 0 } });
    await p.apply("s", "l1", 1, false);
    await rej(p.apply("s", "l1", 1, false), "CONFLICT");
  });
  it("apply/requires_free_slot_and_cancel_frees_it", async () => {
    const p = createPromotion({ now: () => base, initial: { totalSlots: 1, smallSellerSharePercent: 0 } });
    const id = await p.apply("s", "l1", 1, true);
    await rej(p.apply("s", "l2", 1, true), "CONFLICT");
    await p.cancel(id, "s");
    expect(await p.apply("s", "l2", 1, true)).toBeTruthy();
  });
  it("apply/requires_reserved_share_for_small_sellers", async () => {
    const p = createPromotion({ now: () => base, initial: { totalSlots: 4, smallSellerSharePercent: 50 } });
    await p.apply("s", "l1", 1, false);
    await p.apply("s", "l2", 1, false);
    await rej(p.apply("s", "l3", 1, false), "CONFLICT"); // 2 slot dicadangkan untuk penjual kecil
    expect(await p.apply("k", "l3", 1, true)).toBeTruthy();
  });
  it("expireDue/effects_expires_only_past_end_and_frees_listing", async () => {
    let now = base;
    const p = createPromotion({ now: () => now });
    await p.apply("s", "l1", 1, true);
    expect(await p.expireDue()).toBe(0);
    now = new Date(base.getTime() + 2 * 86_400_000);
    expect(await p.expireDue()).toBe(1);
    expect(await p.expireDue()).toBe(0);
    expect(await p.isPromoted("l1")).toBe(false);
    expect(await p.apply("s", "l1", 1, true)).toBeTruthy();
  });
  it("listBySeller/effects_only_own_promotions", async () => {
    const p = createPromotion({ now: () => base });
    await p.apply("s1", "l1", 1, true);
    await p.apply("s2", "l2", 1, true);
    expect((await p.listBySeller("s1")).map((x) => x.listing)).toEqual(["l1"]);
  });
});

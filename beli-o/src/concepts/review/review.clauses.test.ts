import { describe, expect, it } from "vitest";
import { createReview } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

const clock = () => { let t = 0; return () => new Date(2026, 0, 1, 0, 0, t++); };

describe("Review (klausa requires dan effects)", () => {
  it("add/requires_rating_integer_1_to_5", async () => {
    const r = createReview();
    for (const bad of [0, 6, -1, 2.5, Number.NaN]) await rej(r.add("b", "oi", "p", bad, ""), "INVALID");
    await r.add("b", "o1", "p", 1, "");
    await r.add("b", "o2", "p", 5, "");
    expect((await r.list("p")).length).toBe(2);
  });
  it("add/requires_item_not_yet_reviewed", async () => {
    const r = createReview();
    await r.add("b", "oi", "p", 4, "");
    await rej(r.add("b2", "oi", "p", 5, ""), "CONFLICT");
  });
  it("reply/requires_review_exists_and_text_1_to_500_chars", async () => {
    const r = createReview();
    await rej(r.reply("zz", "halo"), "NOT_FOUND");
    const id = await r.add("b", "oi", "p", 5, "bagus");
    await rej(r.reply(id, "   "), "INVALID");
    await rej(r.reply(id, "x".repeat(501)), "INVALID");
    await r.reply(id, "x".repeat(500));
    expect((await r.get(id)).reply.length).toBe(500);
  });
  it("reply/effects_trims_replaces_and_sets_time", async () => {
    const r = createReview({ now: clock() });
    const id = await r.add("b", "oi", "p", 5, "bagus");
    await r.reply(id, "  terima kasih ");
    const first = await r.get(id);
    expect(first.reply).toBe("terima kasih");
    expect(first.repliedAt).toBeTruthy();
    await r.reply(id, "sama-sama");
    expect((await r.get(id)).reply).toBe("sama-sama");
  });
  it("get/requires_review_exists", async () => {
    await rej(createReview().get("zz"), "NOT_FOUND");
  });
  it("listByProducts/effects_newest_first_and_filtered", async () => {
    const r = createReview({ now: clock() });
    const a = await r.add("b1", "o1", "p1", 5, "");
    const b = await r.add("b2", "o2", "p2", 4, "");
    await r.add("b3", "o3", "p3", 3, "");
    expect((await r.listByProducts(["p1", "p2"])).map((x) => x.id)).toEqual([b, a]);
  });
  it("removeByBuyer/effects_only_that_buyer", async () => {
    const r = createReview();
    await r.add("b1", "o1", "p", 5, "");
    await r.add("b2", "o2", "p", 4, "");
    await r.removeByBuyer("b1");
    expect((await r.list("p")).map((x) => x.buyer)).toEqual(["b2"]);
  });
});

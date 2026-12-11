import { describe, expect, it } from "vitest";
import { createReview } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

describe("Review", () => {
  it("rating 1-5, satu review per barang, hapus", async () => {
    const r = createReview();
    await rej(r.add("b", "oi", "p", 0, ""), "INVALID");
    await rej(r.add("b", "oi", "p", 2.5, ""), "INVALID");
    const id = await r.add("b", "oi", "p", 5, "bagus");
    await rej(r.add("b", "oi", "p", 4, ""), "CONFLICT");
    expect((await r.list("p")).length).toBe(1);
    await r.remove(id);
    await rej(r.remove(id), "NOT_FOUND");
    await r.add("b", "oi2", "p", 3, "");
    await r.removeByBuyer("b");
    expect(await r.list("p")).toEqual([]);
  });
  it("Review.ratingSummary menghitung rata-rata dan jumlah", async () => {
    const r = createReview();
    await r.add("b1", "i1", "p1", 5, ""); await r.add("b2", "i2", "p1", 4, ""); await r.add("b3", "i3", "p2", 3, "");
    expect(await r.ratingSummary(["p1", "p2", "p3"])).toEqual({ p1: { avg: 4.5, count: 2 }, p2: { avg: 3, count: 1 } });
    expect(await r.ratingSummary([])).toEqual({});
  });
});

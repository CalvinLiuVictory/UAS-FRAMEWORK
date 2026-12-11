import { describe, expect, it } from "vitest";
import { createProduct } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});
const input = (o: Partial<Parameters<ReturnType<typeof createProduct>["create"]>[1]> = {}) => ({ title: "Lampu", description: "belajar", priceIdr: 50000, stock: 5, imageUrl: "", categoryIds: [], ...o });

describe("Product", () => {
  it("create memvalidasi requires", async () => {
    const p = createProduct();
    await rej(p.create("s", input({ title: " " })), "INVALID");
    await rej(p.create("s", input({ priceIdr: 0 })), "INVALID");
    await rej(p.create("s", input({ stock: -1 })), "INVALID");
    await rej(p.create("s", input({ categoryIds: ["x"] })), "INVALID");
  });
  it("update, archive, unarchive hanya oleh pemilik", async () => {
    const p = createProduct();
    const id = await p.create("s", input());
    await rej(p.update(id, "lain", input()), "FORBIDDEN");
    await p.update(id, "s", input({ title: "Baru" }));
    expect((await p.get(id)).title).toBe("Baru");
    await rej(p.unarchive(id, "s"), "CONFLICT");
    await p.archive(id, "s");
    await rej(p.archive(id, "s"), "CONFLICT");
    await p.unarchive(id, "s");
    expect((await p.get(id)).status).toBe("ACTIVE");
    await rej(p.get("nope"), "NOT_FOUND");
  });
  it("takeDown menolak alasan kosong, ganda, dan update setelahnya", async () => {
    const p = createProduct();
    const id = await p.create("s", input());
    await rej(p.takeDown(id, " "), "INVALID");
    await p.takeDown(id, "melanggar");
    await rej(p.takeDown(id, "lagi"), "CONFLICT");
    await rej(p.update(id, "s", input()), "CONFLICT");
  });
  it("stok: reduce, restore, dan batasnya", async () => {
    const p = createProduct();
    const id = await p.create("s", input({ stock: 2 }));
    await p.reduceStock(id, 2);
    await rej(p.reduceStock(id, 1), "CONFLICT");
    await rej(p.reduceStock(id, 0), "INVALID");
    await p.restoreStock(id, 3);
    expect((await p.get(id)).stock).toBe(3);
    await rej(p.restoreStock(id, 0), "INVALID");
  });
  it("listSearchFilter: hanya ACTIVE, kata kunci, kategori, penjual, harga, halaman", async () => {
    const p = createProduct();
    const cat = await p.addCategory("Elektronik");
    const a = await p.create("s1", input({ title: "Lampu meja", priceIdr: 50000, categoryIds: [cat] }));
    await p.create("s2", input({ title: "Buku", description: "kalkulus", priceIdr: 20000 }));
    const arch = await p.create("s1", input({ title: "Lampu lama" }));
    await p.archive(arch, "s1");
    const base = { page: 1, pageSize: 10 };
    expect((await p.listSearchFilter(base)).length).toBe(2);
    expect((await p.listSearchFilter({ ...base, query: "lampu" })).map((x) => x.id)).toEqual([a]);
    expect((await p.listSearchFilter({ ...base, query: "KALKULUS" })).length).toBe(1);
    expect((await p.listSearchFilter({ ...base, categoryId: cat })).length).toBe(1);
    expect((await p.listSearchFilter({ ...base, sellerIds: ["s2"] })).length).toBe(1);
    expect(await p.listSearchFilter({ ...base, sellerIds: [] })).toEqual([]);
    expect((await p.listSearchFilter({ ...base, minPriceIdr: 30000 })).length).toBe(1);
    expect((await p.listSearchFilter({ ...base, maxPriceIdr: 30000 })).length).toBe(1);
    expect((await p.listSearchFilter({ ...base, minPriceIdr: 10000, maxPriceIdr: 60000 })).length).toBe(2);
    expect((await p.listSearchFilter({ page: 2, pageSize: 1 })).length).toBe(1);
    await rej(p.listSearchFilter({ page: 0, pageSize: 10 }), "INVALID");
    await rej(p.listSearchFilter({ page: 1, pageSize: 51 }), "INVALID");
    await rej(p.listSearchFilter({ ...base, minPriceIdr: 5, maxPriceIdr: 1 }), "INVALID");
    expect((await p.listBySeller("s1")).length).toBe(2);
    expect((await p.listBySeller("s1", "ARCHIVED")).length).toBe(1);
    expect((await p.getMany([a, "x"])).length).toBe(1);
  });

  it("listCategories/effects_sorted_with_lainnya_last", async () => {
    const p = createProduct();
    for (const n of ["Lainnya", "Fesyen", "Elektronik"]) await p.addCategory(n);
    expect((await p.listCategories()).map((c) => c.name)).toEqual(["Elektronik", "Fesyen", "Lainnya"]);
  });
});

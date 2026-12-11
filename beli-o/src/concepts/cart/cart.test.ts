import { describe, expect, it } from "vitest";
import { createCart } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

describe("Cart", () => {
  it("add, ubah, hapus, kosongkan, dan hapus keranjang", async () => {
    const c = createCart();
    await rej(c.addItem("b", "i1", 0), "INVALID");
    await c.addItem("b", "i1", 1);
    await c.addItem("b", "i1", 2);
    await c.addItem("b", "i2", 1);
    const lines = await c.summary("b");
    expect(lines.find((l) => l.item === "i1")?.quantity).toBe(3);
    await c.updateQuantity(lines[0].id, "b", 7);
    await rej(c.updateQuantity(lines[0].id, "b", 0), "INVALID");
    await rej(c.updateQuantity(lines[0].id, "lain", 1), "NOT_FOUND");
    await c.removeItem(lines[1].id, "b");
    await c.removeItems("b", ["i1", "zzz"]);
    expect(await c.summary("b")).toEqual([]);
    await c.addItem("b", "i3", 1);
    await c.clear("b");
    await c.addItem("b", "i3", 1);
    await c.deleteCart("b");
    await c.deleteCart("b");
    await rej(c.summary("b"), "NOT_FOUND");
    await rej(c.clear("b"), "NOT_FOUND");
    await rej(c.removeItems("b", []), "NOT_FOUND");
  });
});

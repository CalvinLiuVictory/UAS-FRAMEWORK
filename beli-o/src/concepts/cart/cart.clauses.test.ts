import { describe, expect, it } from "vitest";
import { createCart } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

describe("Cart (klausa requires dan effects)", () => {
  it("addItem/requires_quantity_at_least_1", async () => {
    const c = createCart();
    await rej(c.addItem("b", "i1", 0), "INVALID");
    await rej(c.addItem("b", "i1", -1), "INVALID");
    await rej(c.addItem("b", "i1", 1.5), "INVALID");
    await rej(c.summary("b"), "NOT_FOUND"); // penolakan tidak membuat keranjang
  });
  it("addItem/effects_merges_same_item_into_one_line", async () => {
    const c = createCart();
    await c.addItem("b", "i1", 1);
    await c.addItem("b", "i1", 2);
    const lines = await c.summary("b");
    expect(lines.length).toBe(1);
    expect(lines[0]).toMatchObject({ item: "i1", quantity: 3 });
  });
  it("updateQuantity/requires_item_owned_by_buyer_and_quantity_at_least_1", async () => {
    const c = createCart();
    await c.addItem("b", "i1", 1);
    await c.addItem("lain", "i2", 1);
    const [line] = await c.summary("b");
    await rej(c.updateQuantity(line.id, "lain", 5), "NOT_FOUND");
    await rej(c.updateQuantity("zz", "b", 5), "NOT_FOUND");
    await rej(c.updateQuantity(line.id, "b", 0), "INVALID");
    await c.updateQuantity(line.id, "b", 9);
    expect((await c.summary("b"))[0].quantity).toBe(9);
  });
  it("removeItem/requires_item_owned_by_buyer", async () => {
    const c = createCart();
    await c.addItem("b", "i1", 1);
    const [line] = await c.summary("b");
    await rej(c.removeItem(line.id, "lain"), "NOT_FOUND");
    await c.removeItem(line.id, "b");
    expect(await c.summary("b")).toEqual([]);
    await rej(c.removeItem(line.id, "b"), "NOT_FOUND");
  });
  it("summary_clear_removeItems/requires_cart_exists", async () => {
    const c = createCart();
    await rej(c.summary("b"), "NOT_FOUND");
    await rej(c.clear("b"), "NOT_FOUND");
    await rej(c.removeItems("b", ["i1"]), "NOT_FOUND");
  });
  it("removeItems/effects_removes_only_listed_items", async () => {
    const c = createCart();
    await c.addItem("b", "i1", 1);
    await c.addItem("b", "i2", 1);
    await c.removeItems("b", ["i1"]);
    expect((await c.summary("b")).map((l) => l.item)).toEqual(["i2"]);
  });
  it("deleteCart/effects_removes_cart_and_is_idempotent", async () => {
    const c = createCart();
    await c.addItem("b", "i1", 1);
    await c.deleteCart("b");
    await c.deleteCart("b");
    await rej(c.summary("b"), "NOT_FOUND");
  });
});

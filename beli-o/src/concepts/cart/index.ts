import { requires } from "@/lib/errors";
import { type Clock, MemoryTable, newId, systemClock, type Table } from "@/lib/table";

export interface CartRow { id: string; buyer: string; updatedAt: Date }
export interface CartItemRow { id: string; cart: string; item: string; quantity: number }

export function createCart(opts: { carts?: Table<CartRow>; items?: Table<CartItemRow>; now?: Clock } = {}) {
  const carts = opts.carts ?? new MemoryTable<CartRow>();
  const items = opts.items ?? new MemoryTable<CartItemRow>();
  const now = opts.now ?? systemClock;
  const cartOf = async (buyer: string) => (await carts.all()).find((c) => c.buyer === buyer);
  const needCart = async (buyer: string) => { const c = await cartOf(buyer); requires(c, "NOT_FOUND", "Keranjang tidak ada"); return c; };
  const itemsOf = async (cartId: string) => (await items.all()).filter((i) => i.cart === cartId);
  const touch = (id: string) => carts.update(id, { updatedAt: now() });
  const ownedItem = async (cartItemId: string, buyer: string) => {
    const it = await items.get(cartItemId);
    requires(it, "NOT_FOUND", "Item keranjang tidak ada");
    const c = await cartOf(buyer);
    requires(c && c.id === it.cart, "NOT_FOUND", "Item keranjang bukan milik pembeli");
    return { it, c };
  };
  return {
    async addItem(buyer: string, item: string, quantity: number) {
      requires(Number.isInteger(quantity) && quantity >= 1, "INVALID", "quantity minimal 1");
      const cart = (await cartOf(buyer)) ?? (await carts.insert({ id: newId(), buyer, updatedAt: now() }));
      const existing = (await itemsOf(cart.id)).find((i) => i.item === item);
      if (existing) await items.update(existing.id, { quantity: existing.quantity + quantity });
      else await items.insert({ id: newId(), cart: cart.id, item, quantity });
      await touch(cart.id);
    },
    async updateQuantity(cartItemId: string, buyer: string, newQuantity: number) {
      const { it, c } = await ownedItem(cartItemId, buyer);
      requires(Number.isInteger(newQuantity) && newQuantity >= 1, "INVALID", "newQuantity minimal 1");
      await items.update(it.id, { quantity: newQuantity });
      await touch(c.id);
    },
    async removeItem(cartItemId: string, buyer: string) {
      const { it, c } = await ownedItem(cartItemId, buyer);
      await items.remove(it.id);
      await touch(c.id);
    },
    async removeItems(buyer: string, removeSet: string[]) {
      const c = await needCart(buyer);
      for (const i of await itemsOf(c.id)) if (removeSet.includes(i.item)) await items.remove(i.id);
      await touch(c.id);
    },
    async clear(buyer: string) {
      const c = await needCart(buyer);
      for (const i of await itemsOf(c.id)) await items.remove(i.id);
    },
    async summary(buyer: string) {
      const c = await needCart(buyer);
      return itemsOf(c.id);
    },
    async deleteCart(buyer: string) {
      const c = await cartOf(buyer);
      if (!c) return;
      for (const i of await itemsOf(c.id)) await items.remove(i.id);
      await carts.remove(c.id);
    },
  };
}
export type Cart = ReturnType<typeof createCart>;

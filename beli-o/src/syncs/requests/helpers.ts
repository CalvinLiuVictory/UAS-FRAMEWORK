import { requires } from "@/lib/errors";
import type { Concepts } from "../app";
import { groupBySeller } from "../pure";

/** Pembantu bersama untuk semua sync permintaan. Milik tim (perubahan lewat PR dan persetujuan Calvin). */
export function createHelpers(c: Concepts) {
  const userOf = (session: string) => c.authentication.getUser(session);
  const asRole = async (session: string, role: "BUYER" | "SELLER" | "ADMIN") => {
    const user = await userOf(session);
    requires((await c.authentication.getRole(user)) === role, "FORBIDDEN", `Hanya ${role}`);
    return user;
  };
  const cartGroups = async (user: string) => {
    const lines = await c.cart.summary(user);
    requires(lines.length > 0, "INVALID", "Keranjang kosong");
    const products = await c.product.getMany(lines.map((l) => l.item));
    requires(products.length === lines.length && products.every((p) => p.status === "ACTIVE"), "CONFLICT", "Ada produk yang tidak tersedia");
    return { lines, products, groups: groupBySeller(lines, products) };
  };
  return { userOf, asRole, cartGroups };
}
export type Helpers = ReturnType<typeof createHelpers>;

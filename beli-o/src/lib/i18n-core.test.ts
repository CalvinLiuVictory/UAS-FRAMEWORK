import { describe, expect, it } from "vitest";
import { EN } from "./en";
import { translate } from "./i18n-core";

const slots = (s: string) => (s.match(/\{\w+\}/g) ?? []).sort().join(",");

describe("i18n", () => {
  it("translate: id tetap, en memakai kamus, tanpa padanan memakai teks asli, placeholder diisi", () => {
    expect(translate("id", "Keranjang")).toBe("Keranjang");
    expect(translate("en", "Keranjang")).toBe("Cart");
    expect(translate("en", "Teks yang belum ada padanannya")).toBe("Teks yang belum ada padanannya");
    expect(translate("en", "{n} baru", { n: 3 })).toBe("3 new");
    expect(translate("id", "{n} baru", { n: 3 })).toBe("3 baru");
    expect(translate("en", "{n} baru", {})).toBe("{n} new");
  });
  it("kamus Inggris: setiap kunci punya padanan tak kosong dengan placeholder yang sama", () => {
    const bad = Object.entries(EN).filter(([k, v]) => !v.trim() || slots(k) !== slots(v)).map(([k]) => k);
    expect(bad).toEqual([]);
  });
  it("kunci stabil diterjemahkan per bahasa; kunci tak terdaftar diperlakukan sebagai teks biasa", () => {
    expect(translate("id", "cart.clear")).toBe("Kosongkan keranjang");
    expect(translate("en", "cart.clear")).toBe("Empty cart");
    expect(translate("en", "cart.tidakAda")).toBe("cart.tidakAda");
  });
});

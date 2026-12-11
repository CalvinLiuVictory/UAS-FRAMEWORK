import { describe, expect, it } from "vitest";
import { ADDRESS_FEE_IDR, feeFor, isSmallSeller, SMALL_SELLER_MAX_ORDERS } from "./constants";

describe("feeFor", () => {
  it("titik temu gratis", () => expect(feeFor("MEETING_POINT")).toBe(0));
  it("alamat memakai ADDRESS_FEE_IDR", () => expect(feeFor("ADDRESS")).toBe(ADDRESS_FEE_IDR));
});

describe("isSmallSeller", () => {
  it("di bawah ambang adalah penjual kecil", () => expect(isSmallSeller(SMALL_SELLER_MAX_ORDERS - 1)).toBe(true));
  it("pada ambang bukan penjual kecil", () => expect(isSmallSeller(SMALL_SELLER_MAX_ORDERS)).toBe(false));
});

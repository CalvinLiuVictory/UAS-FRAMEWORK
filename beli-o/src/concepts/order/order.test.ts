import { describe, expect, it } from "vitest";
import { createOrder } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

describe("Order", () => {
  const line = { item: "i", titleSnapshot: "Lampu", unitPriceIdr: 50000, quantity: 2 };
  it("quote menghitung total dan memvalidasi", async () => {
    const o = createOrder();
    expect(await o.quote([line], 1250, 0)).toEqual({ subtotalIdr: 100000, serviceFeeIdr: 1250, deliveryFeeIdr: 0, totalIdr: 101250 });
    await rej(o.quote([], 0, 0), "INVALID");
    await rej(o.quote([{ ...line, quantity: 0 }], 0, 0), "INVALID");
    await rej(o.quote([line], -1, 0), "INVALID");
  });
  it("place memvalidasi handover, pembayaran, dan pembeli", async () => {
    const o = createOrder();
    await rej(o.place("a", "a", [line], "ADDRESS", undefined, "jl", "", "COD", 0, 0), "INVALID");
    await rej(o.place("a", "s", [line], "ADDRESS", undefined, "jl", "", "CASH", 0, 0), "INVALID");
    await rej(o.place("a", "s", [line], "ADDRESS", undefined, " ", "", "COD", 0, 0), "INVALID");
    await rej(o.place("a", "s", [line], "TELEPORT", undefined, "x", "", "COD", 0, 0), "INVALID");
    await rej(o.place("a", "s", [line], "MEETING_POINT", "nope", "", "", "COD", 0, 0), "INVALID");
    const hp = await o.addHandoverPoint("Gerbang", "", "g1");
    await o.setHandoverPointActive(hp, false);
    await rej(o.place("a", "s", [line], "MEETING_POINT", hp, "", "", "COD", 0, 0), "INVALID");
    await o.setHandoverPointActive(hp, true);
    expect((await o.listHandoverPoints("g1")).length).toBe(1);
    expect(await o.listHandoverPoints("g2")).toEqual([]);
    await rej(o.addHandoverPoint(" ", "", "g1"), "INVALID");
    await rej(o.setHandoverPointActive("zz", true), "NOT_FOUND");
    expect(await o.place("a", "s", [line], "MEETING_POINT", hp, "", "", "COD", 1250, 0)).toBeTruthy();
  });
  it("siklus status, pembatalan, dan item diterima", async () => {
    const o = createOrder();
    const id = await o.place("b", "s", [line], "ADDRESS", undefined, "jl", "catatan", "COD", 0, 5000);
    await rej(o.accept(id, "x"), "CONFLICT");
    await rej(o.markReady(id, "s"), "CONFLICT");
    await o.accept(id, "s");
    await o.markReady(id, "s");
    await rej(o.cancel(id, "b"), "CONFLICT");
    await rej(o.markReceived(id, "x"), "CONFLICT");
    await o.markReceived(id, "b");
    const full = await o.get(id);
    expect(full.items.length).toBe(1);
    expect(await o.isItemReceived(full.items[0].id, "b")).toBe(true);
    expect(await o.isItemReceived(full.items[0].id, "lain")).toBe(false);
    await rej(o.isItemReceived("zz", "b"), "NOT_FOUND");
    const id2 = await o.place("b", "s", [line], "ADDRESS", undefined, "jl", "", "COD", 0, 0);
    await rej(o.cancel(id2, "orang"), "FORBIDDEN");
    await o.cancel(id2, "b");
    expect((await o.list("b")).length).toBe(2);
    await rej(o.get("zz"), "NOT_FOUND");
  });
  it("summary dan anonymize", async () => {
    let now = new Date("2026-03-01T00:00:00Z");
    const o = createOrder({ now: () => now });
    const a = await o.place("b1", "s1", [line], "ADDRESS", undefined, "jl", "n", "COD", 1250, 0);
    await o.accept(a, "s1"); await o.markReady(a, "s1"); await o.markReceived(a, "b1");
    await o.place("b2", "s2", [line], "ADDRESS", undefined, "jl", "n", "COD", 0, 0);
    now = new Date("2026-04-01T00:00:00Z");
    await o.place("b3", "s1", [line], "ADDRESS", undefined, "jl", "n", "COD", 0, 0);
    expect(await o.summary(new Date("2026-02-01"), new Date("2026-03-15"))).toEqual({ orderCount: 2, totalIdr: 101250, activeSellers: 2 });
    await rej(o.summary(new Date("2026-05-01"), new Date("2026-01-01")), "INVALID");
    await rej(o.anonymize("b2"), "CONFLICT");
    await o.anonymize("b1");
    expect((await o.get(a)).address).toBe("");
  });
  it("Order.sellerSummary memisahkan pendapatan selesai dan tertunda", async () => {
    const o = createOrder();
    const line = { item: "i", titleSnapshot: "L", unitPriceIdr: 50000, quantity: 2 };
    const a = await o.place("b", "s", [line], "ADDRESS", undefined, "jl", "", "COD", 1250, 10000);
    await o.accept(a, "s"); await o.markReady(a, "s"); await o.markReceived(a, "b");
    await o.place("b", "s", [line], "ADDRESS", undefined, "jl", "", "COD", 1250, 0);
    const c = await o.place("b", "s", [line], "ADDRESS", undefined, "jl", "", "COD", 1250, 0);
    await o.cancel(c, "b");
    expect(await o.sellerSummary("s")).toEqual({ completedOrders: 1, earnedIdr: 100000, last30DaysIdr: 100000, openOrders: 1, pendingIdr: 100000 });
    expect(await o.sellerSummary("lain")).toMatchObject({ completedOrders: 0, earnedIdr: 0 });
  });

  it("accept/requires_confirmed_payment_unless_cod", async () => {
    const o = createOrder();
    for (const method of ["QRIS_SIM", "TRANSFER_SIM"]) {
      const id = await o.place("b", "s", [line], "ADDRESS", undefined, "jl", "", method, 0, 0);
      await rej(o.accept(id, "s"), "CONFLICT"); // UNPAID
      await o.reportPayment(id, "b");
      await rej(o.accept(id, "s"), "CONFLICT"); // REPORTED
      await o.confirmPayment(id, "s");
      await o.accept(id, "s");
      expect((await o.get(id)).status).toBe("ACCEPTED");
    }
    const cod = await o.place("b", "s", [line], "ADDRESS", undefined, "jl", "", "COD", 0, 0);
    await o.accept(cod, "s");
    expect((await o.get(cod)).status).toBe("ACCEPTED");
  });

  it("pembayaran: lapor lalu konfirmasi, hanya untuk non-COD dan pihak yang benar", async () => {
    const o = createOrder();
    const qr = await o.place("b", "s", [line], "ADDRESS", undefined, "jl", "", "QRIS_SIM", 0, 0);
    expect((await o.get(qr)).paymentStatus).toBe("UNPAID");
    await rej(o.reportPayment(qr, "x"), "FORBIDDEN");
    await rej(o.confirmPayment(qr, "s"), "CONFLICT");
    await o.reportPayment(qr, "b");
    expect((await o.get(qr)).paymentStatus).toBe("REPORTED");
    await rej(o.reportPayment(qr, "b"), "CONFLICT");
    await rej(o.confirmPayment(qr, "b"), "FORBIDDEN");
    await o.confirmPayment(qr, "s");
    expect((await o.get(qr)).paymentStatus).toBe("CONFIRMED");
    const cod = await o.place("b", "s", [line], "ADDRESS", undefined, "jl", "", "COD", 0, 0);
    await rej(o.reportPayment(cod, "b"), "CONFLICT");
    await o.accept(cod, "s"); await o.markReady(cod, "s"); await o.markReceived(cod, "b");
    expect((await o.get(cod)).paymentStatus).toBe("CONFIRMED");
    const x = await o.place("b", "s", [line], "ADDRESS", undefined, "jl", "", "TRANSFER_SIM", 0, 0);
    await o.cancel(x, "b");
    await rej(o.reportPayment(x, "b"), "CONFLICT");
  });
});

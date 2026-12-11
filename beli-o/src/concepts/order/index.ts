import { requires } from "@/lib/errors";
import { type Clock, MemoryTable, newId, systemClock, type Table } from "@/lib/table";

export type OrderStatus = "PENDING" | "ACCEPTED" | "READY" | "RECEIVED" | "CANCELLED";
export type PaymentMethod = "COD" | "TRANSFER_SIM" | "QRIS_SIM";
/** UNPAID: belum dibayar; REPORTED: pembeli melapor sudah bayar; CONFIRMED: penjual mengonfirmasi (COD otomatis saat diterima). */
export type PaymentStatus = "UNPAID" | "REPORTED" | "CONFIRMED";
export type HandoverType = "MEETING_POINT" | "ADDRESS";
export interface OrderRow {
  id: string; buyer: string; seller: string; status: OrderStatus; handoverType: HandoverType; handoverPoint?: string;
  address: string; note: string; paymentMethod: PaymentMethod; paymentStatus: PaymentStatus;
  subtotalIdr: number; serviceFeeIdr: number; deliveryFeeIdr: number; totalIdr: number; placedAt: Date;
}
export interface OrderItemRow { id: string; order: string; item: string; titleSnapshot: string; unitPriceIdr: number; quantity: number }
export interface HandoverPointRow { id: string; name: string; description: string; isActive: boolean; group?: string }
export interface Line { item: string; titleSnapshot: string; unitPriceIdr: number; quantity: number }

function totals(lines: Line[], serviceFee: number, deliveryFee: number) {
  requires(lines.length > 0, "INVALID", "items tidak boleh kosong");
  requires(lines.every((l) => l.unitPriceIdr > 0 && Number.isInteger(l.quantity) && l.quantity >= 1), "INVALID", "Harga harus > 0 dan quantity >= 1");
  requires(serviceFee >= 0 && deliveryFee >= 0, "INVALID", "Biaya tidak boleh negatif");
  const subtotalIdr = lines.reduce((s, l) => s + l.unitPriceIdr * l.quantity, 0);
  return { subtotalIdr, serviceFeeIdr: serviceFee, deliveryFeeIdr: deliveryFee, totalIdr: subtotalIdr + serviceFee + deliveryFee };
}

export function createOrder(opts: { orders?: Table<OrderRow>; items?: Table<OrderItemRow>; points?: Table<HandoverPointRow>; now?: Clock } = {}) {
  const os = opts.orders ?? new MemoryTable<OrderRow>();
  const is = opts.items ?? new MemoryTable<OrderItemRow>();
  const hs = opts.points ?? new MemoryTable<HandoverPointRow>();
  const now = opts.now ?? systemClock;
  const need = async (id: string) => { const o = await os.get(id); requires(o, "NOT_FOUND", "Pesanan tidak ada"); return o; };
  const OPEN: OrderStatus[] = ["PENDING", "ACCEPTED", "READY"];
  return {
    async quote(items: Line[], serviceFee: number, deliveryFee: number) { return totals(items, serviceFee, deliveryFee); },
    async place(buyer: string, seller: string, items: Line[], handoverType: string, handoverPointId: string | undefined, address: string, note: string, paymentMethod: string, serviceFee: number, deliveryFee: number) {
      const t = totals(items, serviceFee, deliveryFee);
      requires(buyer !== seller, "INVALID", "Pembeli tidak boleh sama dengan penjual");
      requires(paymentMethod === "COD" || paymentMethod === "TRANSFER_SIM" || paymentMethod === "QRIS_SIM", "INVALID", "paymentMethod tidak valid");
      requires(handoverType === "MEETING_POINT" || handoverType === "ADDRESS", "INVALID", "handoverType tidak valid");
      if (handoverType === "MEETING_POINT") {
        const h = handoverPointId ? await hs.get(handoverPointId) : undefined;
        requires(h && h.isActive, "INVALID", "Titik temu tidak tersedia");
      } else {
        requires(address.trim() !== "", "INVALID", "address wajib untuk pengantaran");
      }
      const order = await os.insert({
        id: newId(), buyer, seller, status: "PENDING", handoverType, handoverPoint: handoverType === "MEETING_POINT" ? handoverPointId : undefined,
        address, note, paymentMethod, paymentStatus: "UNPAID", ...t, placedAt: now(),
      });
      for (const l of items) await is.insert({ id: newId(), order: order.id, ...l });
      return order.id;
    },
    async accept(orderId: string, seller: string) {
      const o = await need(orderId);
      requires(o.seller === seller && o.status === "PENDING", "CONFLICT", "Pesanan tidak bisa diterima");
      requires(o.paymentMethod === "COD" || o.paymentStatus === "CONFIRMED", "CONFLICT", "Pembayaran belum dikonfirmasi");
      await os.update(orderId, { status: "ACCEPTED" });
    },
    async markReady(orderId: string, seller: string) {
      const o = await need(orderId);
      requires(o.seller === seller && o.status === "ACCEPTED", "CONFLICT", "Pesanan belum bisa ditandai siap");
      await os.update(orderId, { status: "READY" });
    },
    async markReceived(orderId: string, buyer: string) {
      const o = await need(orderId);
      requires(o.buyer === buyer && o.status === "READY", "CONFLICT", "Pesanan belum bisa ditandai diterima");
      await os.update(orderId, { status: "RECEIVED", ...(o.paymentMethod === "COD" ? { paymentStatus: "CONFIRMED" as const } : {}) });
    },
    /** Pembeli melapor sudah membayar (transfer atau QRIS simulasi). */
    async reportPayment(orderId: string, buyer: string) {
      const o = await need(orderId);
      requires(o.buyer === buyer, "FORBIDDEN", "Bukan pembeli pesanan ini");
      requires(o.paymentMethod !== "COD", "CONFLICT", "Pesanan COD dibayar saat serah terima");
      requires(OPEN.includes(o.status) && o.paymentStatus === "UNPAID", "CONFLICT", "Pembayaran tidak bisa dilaporkan");
      await os.update(orderId, { paymentStatus: "REPORTED" });
    },
    /** Penjual mengonfirmasi pembayaran yang dilaporkan pembeli. */
    async confirmPayment(orderId: string, seller: string) {
      const o = await need(orderId);
      requires(o.seller === seller, "FORBIDDEN", "Bukan penjual pesanan ini");
      requires(o.paymentStatus === "REPORTED" && o.status !== "CANCELLED", "CONFLICT", "Tidak ada pembayaran yang menunggu konfirmasi");
      await os.update(orderId, { paymentStatus: "CONFIRMED" });
    },
    async cancel(orderId: string, actor: string) {
      const o = await need(orderId);
      requires(o.buyer === actor || o.seller === actor, "FORBIDDEN", "Bukan pihak pesanan ini");
      requires(o.status === "PENDING" || o.status === "ACCEPTED", "CONFLICT", "Pesanan tidak bisa dibatalkan");
      await os.update(orderId, { status: "CANCELLED" });
    },
    async list(user: string) { return (await os.all()).filter((o) => o.buyer === user || o.seller === user); },
    async get(orderId: string) {
      const o = await need(orderId);
      return { ...o, items: (await is.all()).filter((i) => i.order === orderId) };
    },
    async isItemReceived(orderItemId: string, buyer: string) {
      const it = await is.get(orderItemId);
      requires(it, "NOT_FOUND", "Item pesanan tidak ada");
      const o = await os.get(it.order);
      return !!o && o.buyer === buyer && o.status === "RECEIVED";
    },
    async addHandoverPoint(name: string, description: string, group?: string) {
      requires(name.trim() !== "", "INVALID", "name wajib");
      return (await hs.insert({ id: newId(), name, description, isActive: true, group })).id;
    },
    async setHandoverPointActive(handoverPointId: string, isActive: boolean) {
      requires(await hs.get(handoverPointId), "NOT_FOUND", "Titik temu tidak ada");
      await hs.update(handoverPointId, { isActive });
    },
    async listHandoverPoints(group: string) { return (await hs.all()).filter((h) => h.isActive && h.group === group); },
    async summary(from: Date, to: Date) {
      requires(from.getTime() <= to.getTime(), "INVALID", "from harus <= to");
      const inRange = (await os.all()).filter((o) => o.placedAt >= from && o.placedAt <= to);
      return {
        orderCount: inRange.length,
        totalIdr: inRange.filter((o) => o.status === "RECEIVED").reduce((s, o) => s + o.totalIdr, 0),
        activeSellers: new Set(inRange.map((o) => o.seller)).size,
      };
    },
    /** Pendapatan penjual dihitung dari subtotal barang (biaya layanan bukan milik penjual). */
    async sellerSummary(seller: string) {
      const mine = (await os.all()).filter((o) => o.seller === seller);
      const sum = (xs: OrderRow[]) => xs.reduce((s, o) => s + o.subtotalIdr, 0);
      const done = mine.filter((o) => o.status === "RECEIVED");
      const since = now().getTime() - 30 * 86_400_000;
      return {
        completedOrders: done.length,
        earnedIdr: sum(done),
        last30DaysIdr: sum(done.filter((o) => o.placedAt.getTime() >= since)),
        openOrders: mine.filter((o) => OPEN.includes(o.status)).length,
        pendingIdr: sum(mine.filter((o) => OPEN.includes(o.status))),
      };
    },
    async anonymize(user: string) {
      const mine = (await os.all()).filter((o) => o.buyer === user || o.seller === user);
      requires(!mine.some((o) => OPEN.includes(o.status)), "CONFLICT", "Masih ada pesanan terbuka");
      for (const o of mine) await os.update(o.id, { address: "", note: "" });
    },
  };
}
export type Order = ReturnType<typeof createOrder>;

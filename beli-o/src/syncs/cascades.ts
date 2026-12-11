import type { Concepts } from "./app";
import { domainOf } from "./pure";
import type { Bus } from "./engine";
import type { Line } from "@/concepts/order";
import type { NotificationKind } from "@/concepts/notification";

type Reg = (bus: Bus, c: Concepts) => void;
type Args = unknown[];

export const s01InitPreferenceOnRegister: Reg = (bus, c) =>
  bus.on("Authentication.register", async (_a, r) => { await c.preference.initialize((r as { user: string }).user); });

export const s02JoinCommunityOnVerify: Reg = (bus, c) =>
  bus.on("Authentication.verifyEmail", async (_a, r) => {
    const { user, email } = r as { user: string; email: string };
    if (await c.community.matchesDomain(domainOf(email))) await c.community.joinByDomain(user, domainOf(email));
  });

export const s11ReduceStockOnPlace: Reg = (bus, c) =>
  bus.on("Order.place", async (_a, orderId) => {
    for (const l of (await c.order.get(orderId as string)).items) await c.product.reduceStock(l.item, l.quantity);
  });

export const s12RemoveOrderedItemsFromCart: Reg = (bus, c) =>
  bus.on("Order.place", async (a: Args) => { await c.cart.removeItems(a[0] as string, (a[2] as Line[]).map((l) => l.item)); });

export const s13RestoreStockOnCancel: Reg = (bus, c) =>
  bus.on("Order.cancel", async (a: Args) => {
    for (const l of (await c.order.get(a[0] as string)).items) await c.product.restoreStock(l.item, l.quantity);
  });

export const s20EndPromotionsOnTakedown: Reg = (bus, c) =>
  bus.on("Product.takeDown", async (a: Args) => { await c.promotion.cancelForListing(a[0] as string); });

export const s24CleanPreferenceOnDelete: Reg = (bus, c) => bus.on("Authentication.deleteAccount", async (a: Args) => { await c.preference.remove(a[0] as string); });
export const s25CleanCartOnDelete: Reg = (bus, c) => bus.on("Authentication.deleteAccount", async (a: Args) => { await c.cart.deleteCart(a[0] as string); });
export const s26CleanMembershipOnDelete: Reg = (bus, c) => bus.on("Authentication.deleteAccount", async (a: Args) => { await c.community.removeUser(a[0] as string); });
export const s27CleanReviewsOnDelete: Reg = (bus, c) => bus.on("Authentication.deleteAccount", async (a: Args) => { await c.review.removeByBuyer(a[0] as string); });
export const s28AnonymizeOrdersOnDelete: Reg = (bus, c) => bus.on("Authentication.deleteAccount", async (a: Args) => { await c.order.anonymize(a[0] as string); });

/** S33 sampai S36: notifikasi untuk pembeli dan penjual saat pesanan atau pembayaran berubah (milik Edgard). */
const orderEvent = (event: string, kind: NotificationKind, to: "buyer" | "seller" | "other"): Reg => (bus, c) =>
  bus.on(event, async (a: Args, r) => {
    const id = event === "Order.place" ? (r as string) : (a[0] as string);
    const o = await c.order.get(id);
    const target = to === "buyer" ? o.buyer : to === "seller" ? o.seller : o.buyer === a[1] ? o.seller : o.buyer;
    await c.notification.notify(target, kind, id);
  });
export const s33NotifySellerOnPlace = orderEvent("Order.place", "ORDER_PLACED", "seller");
export const s34NotifyBuyerOnProgress: Reg = (bus, c) => {
  orderEvent("Order.accept", "ORDER_ACCEPTED", "buyer")(bus, c);
  orderEvent("Order.markReady", "ORDER_READY", "buyer")(bus, c);
  orderEvent("Order.markReceived", "ORDER_RECEIVED", "seller")(bus, c);
  orderEvent("Order.cancel", "ORDER_CANCELLED", "other")(bus, c);
};
export const s35NotifySellerOnPaymentReport = orderEvent("Order.reportPayment", "PAYMENT_REPORTED", "seller");
export const s36NotifyBuyerOnPaymentConfirm = orderEvent("Order.confirmPayment", "PAYMENT_CONFIRMED", "buyer");
export const s37CleanNotificationsOnDelete: Reg = (bus, c) => bus.on("Authentication.deleteAccount", async (a: Args) => { await c.notification.removeByUser(a[0] as string); });

/** Foto KTP ikut terhapus bersama akun. */
export const s38CleanVerificationDocsOnDelete: Reg = (bus, c) => bus.on("Authentication.deleteAccount", async (a: Args) => { await c.sellerVerification.removeBySeller(a[0] as string); });

export const allCascades: Reg[] = [
  s01InitPreferenceOnRegister, s02JoinCommunityOnVerify, s11ReduceStockOnPlace, s12RemoveOrderedItemsFromCart,
  s13RestoreStockOnCancel, s20EndPromotionsOnTakedown, s24CleanPreferenceOnDelete, s25CleanCartOnDelete,
  s26CleanMembershipOnDelete, s27CleanReviewsOnDelete, s28AnonymizeOrdersOnDelete,
  s33NotifySellerOnPlace, s34NotifyBuyerOnProgress, s35NotifySellerOnPaymentReport, s36NotifyBuyerOnPaymentConfirm, s37CleanNotificationsOnDelete,
  s38CleanVerificationDocsOnDelete,
];

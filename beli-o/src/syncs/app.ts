import { createAuthentication } from "@/concepts/authentication";
import { createCart } from "@/concepts/cart";
import { createCommunity } from "@/concepts/community";
import { createNotification } from "@/concepts/notification";
import { createOrder } from "@/concepts/order";
import { createPreference } from "@/concepts/preference";
import { createProduct } from "@/concepts/product";
import { createPromotion } from "@/concepts/promotion";
import { createReview } from "@/concepts/review";
import { createSellerVerification } from "@/concepts/seller-verification";
import type { Clock } from "@/lib/table";
import { allCascades } from "./cascades";
import { Bus, instrument } from "./engine";
import { createRequests } from "./requests";

export interface Concepts {
  authentication: ReturnType<typeof createAuthentication>;
  cart: ReturnType<typeof createCart>;
  community: ReturnType<typeof createCommunity>;
  notification: ReturnType<typeof createNotification>;
  order: ReturnType<typeof createOrder>;
  preference: ReturnType<typeof createPreference>;
  product: ReturnType<typeof createProduct>;
  promotion: ReturnType<typeof createPromotion>;
  review: ReturnType<typeof createReview>;
  sellerVerification: ReturnType<typeof createSellerVerification>;
}

/** Merangkai concept, mendaftarkan sync cascade, dan menyediakan sync permintaan. */
export interface Stores {
  authentication?: Parameters<typeof createAuthentication>[0];
  cart?: Parameters<typeof createCart>[0];
  community?: Parameters<typeof createCommunity>[0];
  notification?: Parameters<typeof createNotification>[0];
  order?: Parameters<typeof createOrder>[0];
  preference?: Parameters<typeof createPreference>[0];
  product?: Parameters<typeof createProduct>[0];
  promotion?: Parameters<typeof createPromotion>[0];
  review?: Parameters<typeof createReview>[0];
  sellerVerification?: Parameters<typeof createSellerVerification>[0];
}

export function createApp(opts: { now?: Clock; stores?: Stores } = {}) {
  const bus = new Bus();
  const s = opts.stores ?? {};
  const o = (k: keyof Stores) => ({ ...(s[k] as object | undefined), now: opts.now });
  const wrap = <T extends object>(name: string, c: T) => instrument(name, c, bus);
  const concepts: Concepts = {
    authentication: wrap("Authentication", createAuthentication(o("authentication"))),
    cart: wrap("Cart", createCart(o("cart"))),
    community: wrap("Community", createCommunity(o("community"))),
    notification: wrap("Notification", createNotification(o("notification"))),
    order: wrap("Order", createOrder(o("order"))),
    preference: wrap("Preference", createPreference(o("preference"))),
    product: wrap("Product", createProduct(o("product"))),
    promotion: wrap("Promotion", createPromotion(o("promotion"))),
    review: wrap("Review", createReview(o("review"))),
    sellerVerification: wrap("SellerVerification", createSellerVerification(o("sellerVerification"))),
  };
  for (const reg of allCascades) reg(bus, concepts);
  return { concepts, requests: createRequests(concepts), bus };
}

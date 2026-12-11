import { authRoutes } from "./auth";
import { productRoutes } from "./product";
import { cartRoutes } from "./cart";
import { orderRoutes } from "./order";
import { reviewRoutes } from "./review";
import { promotionRoutes } from "./promotion";
import { preferenceRoutes } from "./preference";
import { verificationRoutes } from "./verification";
import { communityRoutes } from "./community";
import { notificationRoutes } from "./notification";

/** Gabungan semua route. Nomor di komentar mengikuti docs/api-table.md. */
export const R = {
  ...authRoutes,
  ...productRoutes,
  ...cartRoutes,
  ...orderRoutes,
  ...reviewRoutes,
  ...promotionRoutes,
  ...preferenceRoutes,
  ...verificationRoutes,
  ...communityRoutes,
  ...notificationRoutes,
};

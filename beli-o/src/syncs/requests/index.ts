import type { Concepts } from "../app";
import { authVerificationRequests } from "./authVerification";
import { cartReviewRequests } from "./cartReview";
import { createHelpers } from "./helpers";
import { orderRequests } from "./order";
import { productRequests } from "./product";
import { promoPrefRequests } from "./promoPref";

/** Sync berpola `when Request.*`. Satu fungsi satu sync, dikelompokkan per pemilik. */
export function createRequests(c: Concepts) {
  const h = createHelpers(c);
  return { ...productRequests(c, h), ...orderRequests(c, h), ...cartReviewRequests(c, h), ...promoPrefRequests(c, h), ...authVerificationRequests(c, h) };
}
export type Requests = ReturnType<typeof createRequests>;

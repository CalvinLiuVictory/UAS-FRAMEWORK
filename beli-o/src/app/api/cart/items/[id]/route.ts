import { route } from "@/api/runtime";
import { R } from "@/api/routes";

export const PATCH = route(R.updateCartItem);
export const DELETE = route(R.removeCartItem);

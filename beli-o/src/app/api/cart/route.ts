import { route } from "@/api/runtime";
import { R } from "@/api/routes";

export const GET = route(R.getCart);
export const DELETE = route(R.clearCart);

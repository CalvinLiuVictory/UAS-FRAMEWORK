import { route } from "@/api/runtime";
import { R } from "@/api/routes";

export const GET = route(R.listPromotions);
export const POST = route(R.applyPromotion);

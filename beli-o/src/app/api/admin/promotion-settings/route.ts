import { route } from "@/api/runtime";
import { R } from "@/api/routes";

export const GET = route(R.getPromotionSettings);
export const PATCH = route(R.promotionSettings);

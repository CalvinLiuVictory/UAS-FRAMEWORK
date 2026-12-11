import { route } from "@/api/runtime";
import { R } from "@/api/routes";

export const POST = route(R.expirePromotions);

// Vercel Cron memanggil dengan GET dan header Authorization: Bearer <CRON_SECRET>.
export const GET = route(R.expirePromotions);

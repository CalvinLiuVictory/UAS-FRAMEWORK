import { route } from "@/api/runtime";
import { R } from "@/api/routes";

export const GET = route(R.listOrders);
export const POST = route(R.placeOrder);

import { route } from "@/api/runtime";
import { R } from "@/api/routes";

export const GET = route(R.getProduct);
export const PATCH = route(R.updateProduct);

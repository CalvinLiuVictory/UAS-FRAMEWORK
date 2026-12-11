import { route } from "@/api/runtime";
import { R } from "@/api/routes";

export const GET = route(R.listProducts);
export const POST = route(R.createProduct);

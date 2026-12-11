import { route } from "@/api/runtime";
import { R } from "@/api/routes";

export const GET = route(R.getAccount);
export const PATCH = route(R.updateAccount);
export const DELETE = route(R.deleteAccount);

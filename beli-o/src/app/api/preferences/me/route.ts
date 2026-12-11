import { route } from "@/api/runtime";
import { R } from "@/api/routes";

export const GET = route(R.getPreference);
export const PATCH = route(R.patchPreference);

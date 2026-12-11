import { cookies } from "next/headers";
import { type Lang, translate } from "./i18n-core";

export async function getLang(): Promise<Lang> { return (await cookies()).get("lang")?.value === "en" ? "en" : "id"; }
export async function getTheme(): Promise<"light" | "dark" | null> { const v = (await cookies()).get("theme")?.value; return v === "dark" || v === "light" ? v : null; }
export async function getT() { const l = await getLang(); return (id: string, vars?: Record<string, string | number>) => translate(l, id, vars); }

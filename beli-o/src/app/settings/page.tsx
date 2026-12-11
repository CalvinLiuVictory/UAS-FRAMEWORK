import type { Metadata } from "next";
import { getT } from "@/lib/i18n-server";
import { requireRole } from "@/lib/viewer";
import { SettingsView } from "./view";
export async function generateMetadata(): Promise<Metadata> { const t = await getT(); return { title: t("Pengaturan privasi") }; }
export default async function Page() { const v = await requireRole(["BUYER", "SELLER"], "/settings"); return <SettingsView role={v.role as "BUYER" | "SELLER"} />; }

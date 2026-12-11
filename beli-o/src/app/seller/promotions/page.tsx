import type { Metadata } from "next";
import { getT } from "@/lib/i18n-server";
import { requireRole } from "@/lib/viewer";
import { PromotionsView } from "./view";
export async function generateMetadata(): Promise<Metadata> { const t = await getT(); return { title: t("Promosi saya") }; }
export default async function Page() { await requireRole(["SELLER"], "/seller/promotions"); return <PromotionsView />; }

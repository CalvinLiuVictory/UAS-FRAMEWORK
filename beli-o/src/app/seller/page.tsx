import type { Metadata } from "next";
import { getT } from "@/lib/i18n-server";
import { requireRole } from "@/lib/viewer";
import { SellerDashboard } from "./view";
export async function generateMetadata(): Promise<Metadata> { const t = await getT(); return { title: t("Dashboard penjual") }; }
export default async function Page() { await requireRole(["SELLER"], "/seller"); return <SellerDashboard />; }

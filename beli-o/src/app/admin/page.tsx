import type { Metadata } from "next";
import { getT } from "@/lib/i18n-server";
import { requireRole } from "@/lib/viewer";
import { AdminReports } from "./view";
export async function generateMetadata(): Promise<Metadata> { const t = await getT(); return { title: t("Laporan admin") }; }
export default async function Page() { await requireRole(["ADMIN"], "/admin"); return <AdminReports />; }

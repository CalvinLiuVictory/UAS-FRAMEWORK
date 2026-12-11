import type { Metadata } from "next";
import { getT } from "@/lib/i18n-server";
import { requireRole } from "@/lib/viewer";
import { ModerationView } from "./view";
export async function generateMetadata(): Promise<Metadata> { const t = await getT(); return { title: t("Verifikasi dan moderasi") }; }
export default async function Page() { await requireRole(["ADMIN"], "/admin/verifications"); return <ModerationView />; }

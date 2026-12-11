import type { Metadata } from "next";
import { getT } from "@/lib/i18n-server";
import { requireRole } from "@/lib/viewer";
import { AccountView } from "./view";
export async function generateMetadata(): Promise<Metadata> { const t = await getT(); return { title: t("Akun saya") }; }
export default async function Page() { const v = await requireRole(["BUYER", "SELLER", "ADMIN"], "/account"); return <AccountView email={v.email} role={v.role} />; }

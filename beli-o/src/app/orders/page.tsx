import type { Metadata } from "next";
import { getT } from "@/lib/i18n-server";
import { requireRole } from "@/lib/viewer";
import { OrdersView } from "./view";
export async function generateMetadata(): Promise<Metadata> { const t = await getT(); return { title: t("Pesanan saya") }; }
export default async function Page() { await requireRole(["BUYER"], "/orders"); return <OrdersView />; }

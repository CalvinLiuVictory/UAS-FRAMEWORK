import { getT } from "@/lib/i18n-server";
import type { Metadata } from "next";
import { requireRole } from "@/lib/viewer";
import { CartView } from "./view";
export async function generateMetadata(): Promise<Metadata> { return { title: (await getT())("Keranjang") }; }
export default async function Page() { await requireRole(["BUYER"], "/cart"); return <CartView />; }

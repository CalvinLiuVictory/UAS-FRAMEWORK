import { getT } from "@/lib/i18n-server";
import type { Metadata } from "next";
import { requireRole } from "@/lib/viewer";
import { CheckoutView } from "./view";
export async function generateMetadata(): Promise<Metadata> { return { title: (await getT())("Checkout") }; }
export default async function Page() { await requireRole(["BUYER"], "/checkout"); return <CheckoutView />; }

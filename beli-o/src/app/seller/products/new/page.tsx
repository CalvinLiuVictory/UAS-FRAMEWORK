import type { Metadata } from "next";
import { getT } from "@/lib/i18n-server";
import { requireRole } from "@/lib/viewer";
import { ProductForm } from "../form";
export async function generateMetadata(): Promise<Metadata> { const t = await getT(); return { title: t("Tambah produk") }; }
export default async function Page() { await requireRole(["SELLER"], "/seller/products/new"); return <ProductForm />; }

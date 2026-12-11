import type { Metadata } from "next";
import { getT } from "@/lib/i18n-server";
import { requireRole } from "@/lib/viewer";
import { ProductForm } from "../../form";
export async function generateMetadata(): Promise<Metadata> { const t = await getT(); return { title: t("Ubah produk") }; }
export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  await requireRole(["SELLER"], `/seller/products/${id}/edit`);
  return <ProductForm id={id} />;
}

import { getViewer } from "@/lib/viewer";
import { ProductView } from "./view";
export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  const [{ id }, v] = await Promise.all([params, getViewer()]);
  return <ProductView id={id} role={v?.role ?? null} />;
}

import { redirect } from "next/navigation";
import { getViewer } from "@/lib/viewer";
import { HomeView } from "./home-view";

export default async function Home({ searchParams }: { searchParams: Promise<{ denied?: string }> }) {
  const v = await getViewer();
  if (v?.role === "SELLER") redirect("/seller");
  if (v?.role === "ADMIN") redirect("/admin");
  const sp = await searchParams;
  return <HomeView role={v?.role ?? null} denied={!!sp.denied} />;
}

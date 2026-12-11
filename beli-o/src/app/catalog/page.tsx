import { getT } from "@/lib/i18n-server";
import type { Metadata } from "next";
import { Suspense } from "react";
import { getViewer } from "@/lib/viewer";
import { CatalogView } from "./view";
export async function generateMetadata(): Promise<Metadata> { return { title: (await getT())("Katalog") }; }
export default async function Page() {
  const v = await getViewer();
  return <Suspense><CatalogView loggedIn={!!v} /></Suspense>;
}

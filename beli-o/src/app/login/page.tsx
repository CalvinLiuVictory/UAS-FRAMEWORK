import { getT } from "@/lib/i18n-server";
import type { Metadata } from "next";
import { Suspense } from "react";
import { LoginForm } from "./form";
export async function generateMetadata(): Promise<Metadata> { return { title: (await getT())("Masuk") }; }
export default function Page() { return <Suspense><LoginForm /></Suspense>; }

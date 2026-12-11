import { getT } from "@/lib/i18n-server";
import type { Metadata } from "next";
import { RegisterForm } from "./form";
export async function generateMetadata(): Promise<Metadata> { return { title: (await getT())("Daftar") }; }
export default function Page() { return <RegisterForm />; }

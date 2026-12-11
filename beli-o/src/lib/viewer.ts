import { redirect } from "next/navigation";
import { currentSessionToken } from "@/auth";
import { getApp } from "@/lib/db";

export type ViewerRole = "BUYER" | "SELLER" | "ADMIN";
export interface Viewer { id: string; role: ViewerRole; name: string; email: string }

/** Pengguna saat ini di sisi server (untuk menu dan penjagaan halaman). Null bila belum login. */
export async function getViewer(): Promise<Viewer | null> {
  try {
    const token = await currentSessionToken();
    if (!token) return null;
    const { authentication } = getApp().concepts;
    const id = await authentication.getUser(token);
    const p = await authentication.profile(id);
    return { id, role: p.role, name: p.name, email: p.email };
  } catch {
    return null;
  }
}

/** Penjagaan halaman. Belum login diarahkan ke Login, peran salah ke Beranda. */
export async function requireRole(roles: ViewerRole[], next?: string): Promise<Viewer> {
  const v = await getViewer();
  if (!v) redirect(`/login${next ? `?next=${encodeURIComponent(next)}` : ""}`);
  if (!roles.includes(v.role)) redirect("/?denied=1");
  return v;
}

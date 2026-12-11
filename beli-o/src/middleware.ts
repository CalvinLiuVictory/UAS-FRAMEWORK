import { NextResponse, type NextRequest } from "next/server";
import { buildCsp, hasSessionCookie, isProtectedPath, loginRedirectPath } from "@/lib/security";

/** Lapisan pertama: halaman terlindung tanpa cookie sesi langsung ke /login. Peran dan keabsahan sesi tetap dicek `requireRole`. Juga memasang CSP ber-nonce. */
export function middleware(req: NextRequest) {
  const { pathname, search } = req.nextUrl;
  if (isProtectedPath(pathname) && !hasSessionCookie(req.cookies.getAll().map((c) => c.name))) {
    return NextResponse.redirect(new URL(loginRedirectPath(pathname, search), req.url));
  }
  const nonce = btoa(crypto.randomUUID());
  const csp = buildCsp(nonce, process.env.NODE_ENV !== "production");
  const headers = new Headers(req.headers);
  headers.set("x-nonce", nonce);
  headers.set("content-security-policy", csp);
  const res = NextResponse.next({ request: { headers } });
  res.headers.set("content-security-policy", csp);
  return res;
}

export const config = {
  matcher: [{ source: "/((?!api|_next/static|_next/image|favicon.ico|icon.svg).*)", missing: [{ type: "header", key: "next-router-prefetch" }, { type: "header", key: "purpose", value: "prefetch" }] }],
};

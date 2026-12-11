/** Fungsi murni untuk middleware: penjagaan awal dan Content-Security-Policy. */
export const PROTECTED_PREFIXES = ["/seller", "/admin", "/cart", "/checkout", "/orders", "/settings", "/account"];

export function isProtectedPath(pathname: string): boolean {
  return PROTECTED_PREFIXES.some((p) => pathname === p || pathname.startsWith(p + "/"));
}

/** Auth.js menyimpan JWT di cookie ini (dipecah jadi .0, .1 bila besar). Hanya cek keberadaan; keabsahan dicek di server. */
export function hasSessionCookie(names: string[]): boolean {
  return names.some((n) => /^(__Secure-)?authjs\.session-token(\.\d+)?$/.test(n));
}

export function loginRedirectPath(pathname: string, search = ""): string {
  return `/login?next=${encodeURIComponent(pathname + search)}`;
}

export function buildCsp(nonce: string, dev = false): string {
  return [
    "default-src 'self'",
    `script-src 'self' 'nonce-${nonce}' 'strict-dynamic'${dev ? " 'unsafe-eval'" : ""}`,
    "style-src 'self' 'unsafe-inline'",
    "img-src 'self' data: blob: https://*.public.blob.vercel-storage.com",
    "font-src 'self'",
    "connect-src 'self'",
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ].join("; ");
}

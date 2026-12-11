import { describe, expect, it } from "vitest";
import { buildCsp, hasSessionCookie, isProtectedPath, loginRedirectPath } from "./security";

describe("security", () => {
  it("isProtectedPath: prefix terlindung dan turunannya, bukan yang mirip", () => {
    for (const p of ["/seller", "/seller/products/new", "/admin/verifications", "/cart", "/checkout", "/orders", "/settings", "/account"]) expect(isProtectedPath(p)).toBe(true);
    for (const p of ["/", "/catalog", "/login", "/products/1", "/sellers", "/cartoon"]) expect(isProtectedPath(p)).toBe(false);
  });
  it("hasSessionCookie mengenali cookie Auth.js (aman, dipecah) dan menolak lainnya", () => {
    expect(hasSessionCookie(["authjs.session-token"])).toBe(true);
    expect(hasSessionCookie(["__Secure-authjs.session-token"])).toBe(true);
    expect(hasSessionCookie(["__Secure-authjs.session-token.0", "x"])).toBe(true);
    expect(hasSessionCookie(["lang", "theme", "authjs.csrf-token"])).toBe(false);
    expect(hasSessionCookie([])).toBe(false);
  });
  it("loginRedirectPath menyandikan tujuan beserta query", () => {
    expect(loginRedirectPath("/cart")).toBe("/login?next=%2Fcart");
    expect(loginRedirectPath("/orders", "?a=1")).toBe("/login?next=%2Forders%3Fa%3D1");
  });
  it("buildCsp: nonce, tanpa unsafe-inline untuk skrip, eval hanya saat dev", () => {
    const prod = buildCsp("abc");
    expect(prod).toContain("'nonce-abc'");
    expect(prod).toMatch(/script-src [^;]*/);
    expect(prod.match(/script-src [^;]*/)![0]).not.toContain("unsafe");
    expect(prod).toContain("frame-ancestors 'none'");
    expect(prod).toContain("object-src 'none'");
    expect(buildCsp("abc", true)).toContain("'unsafe-eval'");
  });
});

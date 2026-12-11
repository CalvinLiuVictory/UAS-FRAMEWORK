import { describe, expect, it } from "vitest";
import { createAuthentication } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

describe("Authentication", () => {
  it("register, verifikasi, login, sesi, hapus akun", async () => {
    let now = new Date("2026-01-01T00:00:00Z");
    const a = createAuthentication({ now: () => now });
    await rej(a.register("A", "a@kampus.ac.id", "pendek", "BUYER"), "INVALID");
    await rej(a.register("A", "a@kampus.ac.id", "rahasia123", "ADMIN"), "INVALID");
    await rej(a.register("A", "salah", "rahasia123", "BUYER"), "INVALID");
    const r = await a.register("A", "A@Kampus.ac.id", "rahasia123", "BUYER");
    await rej(a.register("B", "a@kampus.ac.id", "rahasia123", "BUYER"), "CONFLICT");
    await rej(a.login("a@kampus.ac.id", "rahasia123"), "FORBIDDEN");
    await rej(a.verifyEmail("salah"), "INVALID");
    expect(await a.verifyEmail(r.verificationToken)).toEqual({ user: r.user, email: "a@kampus.ac.id" });
    await rej(a.verifyEmail(r.verificationToken), "INVALID");
    await rej(a.login("a@kampus.ac.id", "salah-salah"), "UNAUTHENTICATED");
    await rej(a.login("tidak@ada.id", "rahasia123"), "UNAUTHENTICATED");
    const s = await a.login("a@kampus.ac.id", "rahasia123");
    expect(await a.getUser(s)).toBe(r.user);
    expect(await a.getRole(r.user)).toBe("BUYER");
    await rej(a.getUser("bukan"), "UNAUTHENTICATED");
    await a.logout(s);
    await rej(a.logout(s), "NOT_FOUND");
    const s2 = await a.login("a@kampus.ac.id", "rahasia123");
    now = new Date("2026-02-01T00:00:00Z");
    await rej(a.getUser(s2), "UNAUTHENTICATED");
    await rej(a.deleteAccount(r.user, "salah-salah"), "UNAUTHENTICATED");
    await a.deleteAccount(r.user, "rahasia123");
    await rej(a.login("a@kampus.ac.id", "rahasia123"), "UNAUTHENTICATED");
    expect(await a.getRole(await a.createAdmin("Admin", "admin@x.id", "rahasia123"))).toBe("ADMIN");
  });
  it("token verifikasi kedaluwarsa ditolak", async () => {
    let now = new Date("2026-01-01T00:00:00Z");
    const a = createAuthentication({ now: () => now, tokenHours: 1 });
    const r = await a.register("A", "a@x.id", "rahasia123", "SELLER");
    now = new Date("2026-01-01T02:00:00Z");
    await rej(a.verifyEmail(r.verificationToken), "INVALID");
  });
  it("Authentication: profil, ubah nama, ubah password", async () => {
    const a = createAuthentication();
    const r = await a.register("Ani", "ani@x.id", "rahasia123", "BUYER");
    expect(await a.profile(r.user)).toEqual({ id: r.user, name: "Ani", email: "ani@x.id", role: "BUYER" });
    await rej(a.updateProfile(r.user, " "), "INVALID");
    await rej(a.updateProfile(r.user, "x".repeat(81)), "INVALID");
    await a.updateProfile(r.user, "  Ani Baru ");
    expect((await a.profile(r.user)).name).toBe("Ani Baru");
    await rej(a.changePassword(r.user, "salah-salah", "passwordbaru1"), "UNAUTHENTICATED");
    await rej(a.changePassword(r.user, "rahasia123", "pendek"), "INVALID");
    await rej(a.changePassword(r.user, "rahasia123", "rahasia123"), "INVALID");
    await a.changePassword(r.user, "rahasia123", "passwordbaru1");
    await a.verifyEmail(r.verificationToken);
    await rej(a.login("ani@x.id", "rahasia123"), "UNAUTHENTICATED");
    expect(await a.login("ani@x.id", "passwordbaru1")).toBeTruthy();
    await rej(a.profile("zz"), "NOT_FOUND");
  });
});

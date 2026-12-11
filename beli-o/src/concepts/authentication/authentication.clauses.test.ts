import { describe, expect, it } from "vitest";
import { createAuthentication } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

describe("Authentication (klausa requires dan effects)", () => {
  it("register/requires_password_min_8_and_valid_email", async () => {
    const a = createAuthentication();
    await rej(a.register("A", "a@x.id", "1234567", "BUYER"), "INVALID");
    await rej(a.register("A", "a@b", "rahasia123", "BUYER"), "INVALID");
    await rej(a.register(" ", "a@x.id", "rahasia123", "BUYER"), "INVALID");
    expect((await a.register("A", "a@x.id", "12345678", "BUYER")).user).toBeTruthy();
  });
  it("login/effects_email_is_case_insensitive", async () => {
    const a = createAuthentication();
    const r = await a.register("A", "Ani@X.id", "rahasia123", "SELLER");
    await a.verifyEmail(r.verificationToken);
    expect(await a.login("ANI@x.ID", "rahasia123")).toBeTruthy();
  });
  it("getUser/requires_unexpired_session", async () => {
    let now = new Date("2026-01-01T00:00:00Z");
    const a = createAuthentication({ now: () => now, sessionHours: 1 });
    const r = await a.register("A", "a@x.id", "rahasia123", "BUYER");
    await a.verifyEmail(r.verificationToken);
    const s = await a.login("a@x.id", "rahasia123");
    now = new Date("2026-01-01T01:00:00Z"); // tepat di batas masih sah
    expect(await a.getUser(s)).toBe(r.user);
    now = new Date("2026-01-01T01:00:01Z");
    await rej(a.getUser(s), "UNAUTHENTICATED");
  });
  it("deleteAccount/effects_revokes_sessions_and_anonymizes", async () => {
    const a = createAuthentication();
    const r = await a.register("A", "a@x.id", "rahasia123", "BUYER");
    await a.verifyEmail(r.verificationToken);
    const s = await a.login("a@x.id", "rahasia123");
    await a.deleteAccount(r.user, "rahasia123");
    await rej(a.getUser(s), "UNAUTHENTICATED");
    expect((await a.profile(r.user)).name).toBe("");
  });
  it("updateProfile_changePassword/requires_valid_input", async () => {
    const a = createAuthentication();
    const r = await a.register("A", "a@x.id", "rahasia123", "BUYER");
    await rej(a.updateProfile("zz", "Nama"), "NOT_FOUND");
    await rej(a.changePassword(r.user, "salah-salah", "passwordbaru1"), "UNAUTHENTICATED");
    await rej(a.changePassword(r.user, "rahasia123", "pendek"), "INVALID");
  });
});

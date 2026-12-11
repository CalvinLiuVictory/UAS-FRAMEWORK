import { describe, expect, it } from "vitest";
import { createPreference } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

describe("Preference (klausa requires dan effects)", () => {
  it("initialize/effects_defaults_are_opt_out", async () => {
    const p = createPreference();
    await p.initialize("u");
    expect(await p.get("u")).toMatchObject({ personalizationEnabled: false, promoNotificationFrequency: "OFF" });
  });
  it("initialize/requires_preference_not_yet_exists", async () => {
    const p = createPreference();
    await p.initialize("u");
    await rej(p.initialize("u"), "CONFLICT");
  });
  it("setPersonalization/requires_preference_exists", async () => {
    await rej(createPreference().setPersonalization("u", true), "NOT_FOUND");
  });
  it("setPersonalization/effects_toggles_value", async () => {
    const p = createPreference();
    await p.initialize("u");
    await p.setPersonalization("u", true);
    expect((await p.get("u")).personalizationEnabled).toBe(true);
    await p.setPersonalization("u", false);
    expect((await p.get("u")).personalizationEnabled).toBe(false);
  });
  it("setNotificationFrequency/requires_valid_frequency", async () => {
    const p = createPreference();
    await p.initialize("u");
    for (const f of ["OFF", "WEEKLY", "EVERY_PROMO"]) {
      await p.setNotificationFrequency("u", f);
      expect((await p.get("u")).promoNotificationFrequency).toBe(f);
    }
    await rej(p.setNotificationFrequency("u", "DAILY"), "INVALID");
  });
  it("setNotificationFrequency/requires_preference_exists", async () => {
    await rej(createPreference().setNotificationFrequency("u", "WEEKLY"), "NOT_FOUND");
  });
  it("updatedAt/effects_follows_clock", async () => {
    let t = new Date("2026-01-01T00:00:00Z");
    const p = createPreference({ now: () => t });
    await p.initialize("u");
    t = new Date("2026-01-02T00:00:00Z");
    await p.setPersonalization("u", true);
    expect((await p.get("u")).updatedAt).toEqual(t);
  });
  it("remove/effects_deletes_and_is_idempotent", async () => {
    const p = createPreference();
    await p.initialize("u");
    await p.remove("u");
    await p.remove("u");
    await rej(p.get("u"), "NOT_FOUND");
  });
});

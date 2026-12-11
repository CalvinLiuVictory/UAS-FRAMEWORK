import { describe, expect, it } from "vitest";
import { createPreference } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

describe("Preference", () => {
  it("opt-in secara default dan validasi frekuensi", async () => {
    const p = createPreference();
    await p.initialize("u");
    await rej(p.initialize("u"), "CONFLICT");
    expect((await p.get("u")).personalizationEnabled).toBe(false);
    await p.setPersonalization("u", true);
    await p.setNotificationFrequency("u", "WEEKLY");
    await rej(p.setNotificationFrequency("u", "SETIAP"), "INVALID");
    expect(await p.get("u")).toMatchObject({ personalizationEnabled: true, promoNotificationFrequency: "WEEKLY" });
    await p.remove("u");
    await rej(p.get("u"), "NOT_FOUND");
    await rej(p.setPersonalization("u", true), "NOT_FOUND");
  });
});

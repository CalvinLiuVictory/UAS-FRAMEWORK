import { requires } from "@/lib/errors";
import { type Clock, MemoryTable, systemClock, type Table } from "@/lib/table";

export type Frequency = "OFF" | "WEEKLY" | "EVERY_PROMO";
export interface PreferenceRow { id: string; personalizationEnabled: boolean; promoNotificationFrequency: Frequency; updatedAt: Date }
// Kunci baris adalah user, jadi id == user.

export function createPreference(opts: { table?: Table<PreferenceRow>; now?: Clock } = {}) {
  const t = opts.table ?? new MemoryTable<PreferenceRow>();
  const now = opts.now ?? systemClock;
  const need = async (user: string) => { const r = await t.get(user); requires(r, "NOT_FOUND", "Preference tidak ada"); return r; };
  return {
    async initialize(user: string) {
      requires(!(await t.get(user)), "CONFLICT", "Preference sudah ada");
      await t.insert({ id: user, personalizationEnabled: false, promoNotificationFrequency: "OFF", updatedAt: now() });
    },
    async setPersonalization(user: string, enabled: boolean) {
      await need(user);
      await t.update(user, { personalizationEnabled: enabled, updatedAt: now() });
    },
    async setNotificationFrequency(user: string, frequency: string) {
      await need(user);
      requires(["OFF", "WEEKLY", "EVERY_PROMO"].includes(frequency), "INVALID", "Frekuensi tidak valid");
      await t.update(user, { promoNotificationFrequency: frequency as Frequency, updatedAt: now() });
    },
    async get(user: string) { return need(user); },
    async remove(user: string) { await t.remove(user); },
  };
}
export type Preference = ReturnType<typeof createPreference>;

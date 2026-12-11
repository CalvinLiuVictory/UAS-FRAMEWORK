import { requires } from "@/lib/errors";
import { type Clock, MemoryTable, newId, systemClock, type Table } from "@/lib/table";

export type PStatus = "ACTIVE" | "CANCELLED" | "EXPIRED";
export interface PromotionRow { id: string; listing: string; seller: string; smallSeller: boolean; startsAt: Date; endsAt: Date; status: PStatus }
export interface PromotionSetting { totalSlots: number; smallSellerSharePercent: number; updatedAt: Date }

export interface SettingStore { load(): Promise<PromotionSetting | undefined>; save(s: PromotionSetting): Promise<void> }

export function createPromotion(opts: { table?: Table<PromotionRow>; settings?: SettingStore; now?: Clock; initial?: { totalSlots: number; smallSellerSharePercent: number } } = {}) {
  const t = opts.table ?? new MemoryTable<PromotionRow>();
  const now = opts.now ?? systemClock;
  let mem: PromotionSetting | undefined;
  const store: SettingStore = opts.settings ?? { load: async () => mem, save: async (s) => { mem = s; } };
  const getSetting = async (): Promise<PromotionSetting> =>
    (await store.load()) ?? { totalSlots: opts.initial?.totalSlots ?? 10, smallSellerSharePercent: opts.initial?.smallSellerSharePercent ?? 30, updatedAt: now() };
  const promoted = async (listing: string) => {
    const n = now().getTime();
    return (await active()).some((p) => p.listing === listing && p.startsAt.getTime() <= n && n <= p.endsAt.getTime());
  };
  const active = async () => (await t.all()).filter((p) => p.status === "ACTIVE");
  return {
    async apply(seller: string, listing: string, durationDays: number, isSmallSeller: boolean) {
      requires(Number.isInteger(durationDays) && durationDays >= 1, "INVALID", "durationDays minimal 1");
      const setting = await getSetting();
      const act = await active();
      requires(!act.some((p) => p.listing === listing), "CONFLICT", "Listing sudah dipromosikan");
      requires(act.length < setting.totalSlots, "CONFLICT", "Slot promosi penuh");
      if (!isSmallSeller) {
        const reserved = Math.ceil((setting.totalSlots * setting.smallSellerSharePercent) / 100);
        requires(act.filter((p) => !p.smallSeller).length < setting.totalSlots - reserved, "CONFLICT", "Slot untuk penjual non-kecil penuh");
      }
      const start = now();
      const end = new Date(start.getTime() + durationDays * 86_400_000);
      return (await t.insert({ id: newId(), listing, seller, smallSeller: isSmallSeller, startsAt: start, endsAt: end, status: "ACTIVE" })).id;
    },
    async listBySeller(seller: string) { return (await t.all()).filter((p) => p.seller === seller); },
    async cancel(promotionId: string, seller: string) {
      const p = await t.get(promotionId);
      requires(p, "NOT_FOUND", "Promosi tidak ada");
      requires(p.seller === seller, "FORBIDDEN", "Bukan promosi milik penjual");
      requires(p.status === "ACTIVE", "CONFLICT", "Promosi tidak aktif");
      await t.update(promotionId, { status: "CANCELLED" });
    },
    async cancelForListing(listing: string) {
      for (const p of await active()) if (p.listing === listing) await t.update(p.id, { status: "CANCELLED" });
    },
    async expireDue() {
      const n = now().getTime();
      let expired = 0;
      for (const p of await active()) if (p.endsAt.getTime() < n) { await t.update(p.id, { status: "EXPIRED" }); expired++; }
      return expired;
    },
    async setSmallSellerShare(percent: number) {
      requires(percent >= 0 && percent <= 100, "INVALID", "percent harus 0 sampai 100");
      await store.save({ ...(await getSetting()), smallSellerSharePercent: percent, updatedAt: now() });
    },
    async setTotalSlots(slots: number) {
      requires(Number.isInteger(slots) && slots >= 0, "INVALID", "slots minimal 0");
      await store.save({ ...(await getSetting()), totalSlots: slots, updatedAt: now() });
    },
    async getSetting() { return getSetting(); },
    async isPromoted(listing: string) { return promoted(listing); },
    async promotedAmong(listings: string[]) {
      const out: string[] = [];
      for (const l of listings) if (await promoted(l)) out.push(l);
      return out;
    },
  };
}
export type Promotion = ReturnType<typeof createPromotion>;

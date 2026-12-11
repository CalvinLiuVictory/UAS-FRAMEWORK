import { requires } from "@/lib/errors";
import { type Clock, MemoryTable, newId, systemClock, type Table } from "@/lib/table";

export type NotificationKind = "ORDER_PLACED" | "ORDER_ACCEPTED" | "ORDER_READY" | "ORDER_RECEIVED" | "ORDER_CANCELLED" | "PAYMENT_REPORTED" | "PAYMENT_CONFIRMED";
export interface NotificationRow { id: string; user: string; kind: NotificationKind; orderId?: string; readAt: Date | null; createdAt: Date }

/** Notifikasi dalam aplikasi. Teks tampil dibuat di UI dari `kind`, sehingga ikut bahasa pengguna. */
export function createNotification(opts: { table?: Table<NotificationRow>; now?: Clock } = {}) {
  const t = opts.table ?? new MemoryTable<NotificationRow>();
  const now = opts.now ?? systemClock;
  const mine = async (user: string) => (await t.all()).filter((n) => n.user === user);
  return {
    async notify(user: string, kind: NotificationKind, orderId?: string) {
      requires(user.trim() !== "", "INVALID", "user wajib");
      return (await t.insert({ id: newId(), user, kind, orderId, readAt: null, createdAt: now() })).id;
    },
    /** Terbaru dulu (waktu sama: yang dibuat belakangan lebih dulu), paling banyak `limit`. */
    async list(user: string, limit = 30) {
      return (await mine(user)).reverse().sort((a, b) => b.createdAt.getTime() - a.createdAt.getTime()).slice(0, limit);
    },
    async unreadCount(user: string) { return (await mine(user)).filter((n) => !n.readAt).length; },
    async markRead(notificationId: string, user: string) {
      const n = await t.get(notificationId);
      requires(n && n.user === user, "NOT_FOUND", "Notifikasi tidak ada");
      if (!n.readAt) await t.update(notificationId, { readAt: now() });
    },
    async markAllRead(user: string) {
      for (const n of (await mine(user)).filter((x) => !x.readAt)) await t.update(n.id, { readAt: now() });
    },
    async removeByUser(user: string) { for (const n of await mine(user)) await t.remove(n.id); },
  };
}
export type Notification = ReturnType<typeof createNotification>;

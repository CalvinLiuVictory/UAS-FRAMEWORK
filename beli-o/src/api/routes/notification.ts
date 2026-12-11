import { defineRoute } from "../core";
import { ADMIN, BUYER, SELLER, ok } from "./_shared";

const ANY = [...BUYER, ...SELLER, ...ADMIN];

/** Notifikasi dalam aplikasi (Edgard). Nomor mengikuti docs/api-table.md. */
export const notificationRoutes = {
  /** 60 */ listNotifications: defineRoute({
    roles: ANY,
    async run({ app, user }) { return ok({ items: await app.concepts.notification.list(user), unread: await app.concepts.notification.unreadCount(user) }); },
  }),
  /** 61 */ markNotificationRead: defineRoute({ roles: ANY, async run({ app, user, params }) { await app.concepts.notification.markRead(params.id, user); return ok(); } }),
  /** 62 */ markAllNotificationsRead: defineRoute({ roles: ANY, async run({ app, user }) { await app.concepts.notification.markAllRead(user); return ok(); } }),
};

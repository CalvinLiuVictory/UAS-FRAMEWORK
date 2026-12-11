import { z } from "zod";
import { defineRoute } from "../core";
import { BUYER, ok } from "./_shared";

/** Preferensi dan rekomendasi (Edgard). Nomor mengikuti docs/api-table.md. */
export const preferenceRoutes = {
  /** 38 */ getPreference: defineRoute({ anyRole: true, roles: [], async run({ app, user }) { return ok(await app.concepts.preference.get(user)); } }),
  /** 39 */ patchPreference: defineRoute({
    anyRole: true, roles: [],
    body: z.object({ personalizationEnabled: z.boolean().optional(), promoNotificationFrequency: z.enum(["OFF", "WEEKLY", "EVERY_PROMO"]).optional() }),
    async run({ app, user, body }) {
      if (body.personalizationEnabled !== undefined) await app.concepts.preference.setPersonalization(user, body.personalizationEnabled);
      if (body.promoNotificationFrequency !== undefined) await app.concepts.preference.setNotificationFrequency(user, body.promoNotificationFrequency);
      return ok(await app.concepts.preference.get(user));
    },
  }),
  /** 40 */ recommendations: defineRoute({ roles: [...BUYER], async run({ app, session }) { return ok(await app.requests.getRecommendations(session)); } }),
};

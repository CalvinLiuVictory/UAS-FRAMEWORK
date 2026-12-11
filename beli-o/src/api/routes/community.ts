import { z } from "zod";
import { defineRoute } from "../core";
import { ADMIN, ok, created, none } from "./_shared";

/** Komunitas (Wenzel). Nomor mengikuti docs/api-table.md. */
export const communityRoutes = {
  /** 46 */ myCommunities: defineRoute({ anyRole: true, roles: [], async run({ app, user }) { return ok(await app.concepts.community.communityOf(user)); } }),
  /** 47 */ leaveCommunity: defineRoute({ anyRole: true, roles: [], async run({ app, user, params }) { await app.concepts.community.leave(user, params.id); return none(); } }),
  /** 48 */ createCommunity: defineRoute({
    roles: [...ADMIN], body: z.object({ name: z.string().trim().min(1), location: z.string().trim().min(1), emailDomains: z.array(z.string().trim().min(1)).default([]) }),
    async run({ rt, body }) {
      const id = await rt.atomic(async (app) => {
        const cid = await app.concepts.community.create(body.name, body.location);
        for (const d of body.emailDomains) await app.concepts.community.addDomain(cid, d);
        return cid;
      });
      return created({ id });
    },
  }),
};

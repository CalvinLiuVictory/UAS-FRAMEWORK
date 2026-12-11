import { z } from "zod";
import { defineRoute } from "../core";
import { ok, created, none } from "./_shared";

/** Autentikasi dan akun (Calvin). Nomor mengikuti docs/api-table.md. */
export const authRoutes = {
  /** 1 */ register: defineRoute({
    rateLimit: { limit: 10, windowMs: 60_000 },
    body: z.object({ name: z.string().trim().min(1), email: z.string().email(), password: z.string().min(8), role: z.enum(["BUYER", "SELLER"]) }),
    async run({ app, rt, body }) {
      const r = await app.concepts.authentication.register(body.name, body.email, body.password, body.role);
      if (process.env.AUTO_VERIFY === "true") {
        await app.concepts.authentication.verifyEmail(r.verificationToken);
        return created({ user: r.user, verified: true });
      }
      await rt.sendVerificationEmail(r.email, r.verificationToken);
      return created({ user: r.user });
    },
  }),
  /** 2 */ verifyEmail: defineRoute({
    rateLimit: { limit: 20, windowMs: 60_000 },
    query: z.object({ token: z.string().min(1) }),
    async run({ app, query, req }) {
      await app.concepts.authentication.verifyEmail(query.token);
      return { status: 302, headers: { location: new URL("/login?verified=1", req.url).toString() } };
    },
  }),
  /** 5 */ deleteAccount: defineRoute({
    anyRole: true, roles: [], body: z.object({ password: z.string().min(1) }),
    async run({ app, session, body }) {
      await app.requests.deleteAccount(session, body.password);
      return none();
    },
  }),
  /** 52 */ getAccount: defineRoute({ anyRole: true, roles: [], async run({ app, user }) { return ok(await app.concepts.authentication.profile(user)); } }),
  /** 53 */ updateAccount: defineRoute({
    anyRole: true, roles: [], body: z.object({ name: z.string().trim().min(1).max(80) }),
    async run({ app, user, body }) { await app.concepts.authentication.updateProfile(user, body.name); return ok(await app.concepts.authentication.profile(user)); },
  }),
  /** 54 */ changePassword: defineRoute({
    anyRole: true, roles: [], rateLimit: { limit: 10, windowMs: 60_000 },
    body: z.object({ currentPassword: z.string().min(1), newPassword: z.string().min(8) }),
    async run({ app, user, body }) { await app.concepts.authentication.changePassword(user, body.currentPassword, body.newPassword); return none(); },
  }),
};

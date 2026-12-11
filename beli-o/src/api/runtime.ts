import { currentSessionToken } from "@/auth";
import { getApp, inTransaction } from "@/lib/db";
import { sendVerificationEmail } from "@/lib/mailer";
import { toNext, type Runtime, type RouteDef } from "./core";

export const productionRuntime: Runtime = {
  app: getApp,
  atomic: inTransaction,
  session: () => currentSessionToken(),
  sendVerificationEmail,
  get cronSecret() { return process.env.CRON_SECRET; },
};

/** Dipakai oleh setiap berkas route.ts. */
export const route = (def: RouteDef<never, never>) => toNext(() => productionRuntime, def);

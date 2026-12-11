import { z } from "zod";
import { requires } from "@/lib/errors";
import { checkImage } from "@/lib/image-check";
import { defineRoute } from "../core";
import { SELLER, ADMIN, ok, created } from "./_shared";

/** Verifikasi penjual (Calvin). Nomor mengikuti docs/api-table.md. */
export const verificationRoutes = {
  /** 41: multipart/form-data dengan field `file` (foto KTP). */
  submitVerification: defineRoute({
    roles: [...SELLER], rateLimit: { limit: 5, windowMs: 60_000 },
    async run({ rt, req, user }) {
      const form = await req.formData().catch(() => null);
      const img = await checkImage(form?.get("file"));
      requires(!("error" in img), "INVALID", "error" in img ? img.error : "");
      const data = new Uint8Array(await img.file.arrayBuffer());
      const id = await rt.atomic(async (app) => {
        const doc = await app.concepts.sellerVerification.uploadDocument(user, img.file.type, data);
        return app.concepts.sellerVerification.submit(user, `/api/verifications/documents/${doc}`);
      });
      return created({ id });
    },
  }),
  /** 42 */ myVerification: defineRoute({ roles: [...SELLER], async run({ app, user }) { return ok({ status: await app.concepts.sellerVerification.status(user) }); } }),
  /** 43 */ listVerifications: defineRoute({
    roles: [...ADMIN], query: z.object({ status: z.enum(["PENDING", "APPROVED", "REJECTED"]).optional(), email: z.string().trim().optional() }),
    async run({ app, query }) { return ok(await app.requests.listVerifications(query.status, query.email)); },
  }),
  /** 44 */ approveVerification: defineRoute({ roles: [...ADMIN], async run({ app, session, params }) { await app.requests.approveVerification(session, params.id); return ok(); } }),
  /** 45 */ rejectVerification: defineRoute({
    roles: [...ADMIN], body: z.object({ reason: z.string().trim().min(1) }),
    async run({ app, session, params, body }) { await app.requests.rejectVerification(session, params.id, body.reason); return ok(); },
  }),
  /** 63: foto KTP. Hanya admin dan penjual pemiliknya. */
  verificationDocument: defineRoute({
    roles: ["SELLER", "ADMIN"],
    async run({ app, user, role, params }) {
      const d = await app.concepts.sellerVerification.document(params.id);
      requires(role === "ADMIN" || d.seller === user, "NOT_FOUND", "Dokumen tidak ada");
      return {
        status: 200, raw: new Uint8Array(d.data),
        headers: { "content-type": d.contentType, "cache-control": "private, no-store", "x-content-type-options": "nosniff", "content-disposition": "inline" },
      };
    },
  }),
};

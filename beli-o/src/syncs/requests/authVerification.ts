import { requires } from "@/lib/errors";
import type { Concepts } from "../app";
import type { Helpers } from "./helpers";

/** Verifikasi penjual dan akun (Calvin): S17, S18, S23. */
export function authVerificationRequests(c: Concepts, h: Helpers) {
  const { userOf, asRole } = h;
  return {
    /** Daftar pengajuan untuk admin, disertai nama dan email penjual. Akun yang sudah dihapus dilewati. */
    async listVerifications(status?: string, email?: string) {
      const needle = email?.toLowerCase() ?? "";
      const out = [];
      for (const v of await c.sellerVerification.list(status)) {
        const p = await c.authentication.profile(v.seller);
        if (p.name && p.email.toLowerCase().includes(needle)) out.push({ ...v, sellerName: p.name, sellerEmail: p.email });
      }
      return out;
    },
    /** S17 dan S18. */
    async approveVerification(session: string, id: string) { await c.sellerVerification.approve(id, await asRole(session, "ADMIN")); },
    async rejectVerification(session: string, id: string, reason: string) { await c.sellerVerification.reject(id, await asRole(session, "ADMIN"), reason); },
    /** S23 (S24 sampai S28 berjalan sebagai cascade). */
    async deleteAccount(session: string, password: string) {
      const user = await userOf(session);
      const open = (await c.order.list(user)).filter((o) => ["PENDING", "ACCEPTED", "READY"].includes(o.status));
      requires(open.length === 0, "CONFLICT", "Masih ada pesanan terbuka");
      await c.authentication.deleteAccount(user, password);
    },
  };
}

import { requires } from "@/lib/errors";
import { type Clock, MemoryTable, newId, systemClock, type Table } from "@/lib/table";

export type VStatus = "PENDING" | "APPROVED" | "REJECTED";
export interface VerificationRow {
  id: string; seller: string; status: VStatus; evidenceUrl: string;
  reviewedBy?: string; rejectionReason?: string; submittedAt: Date; reviewedAt?: Date;
}

/** Foto KTP. Tabel terpisah agar daftar pengajuan tidak ikut memuat byte gambar. */
export interface DocumentRow { id: string; seller: string; contentType: string; data: Uint8Array; createdAt: Date }

export function createSellerVerification(opts: { table?: Table<VerificationRow>; documents?: Table<DocumentRow>; now?: Clock } = {}) {
  const t = opts.table ?? new MemoryTable<VerificationRow>();
  const docs = opts.documents ?? new MemoryTable<DocumentRow>();
  const now = opts.now ?? systemClock;
  const pending = async (id: string) => {
    const v = await t.get(id);
    requires(v, "NOT_FOUND", "Pengajuan tidak ada");
    requires(v.status === "PENDING", "CONFLICT", "Pengajuan bukan PENDING");
    return v;
  };
  const latest = async (seller: string) =>
    (await t.all()).filter((v) => v.seller === seller).sort((a, b) => a.submittedAt.getTime() - b.submittedAt.getTime()).at(-1);
  return {
    async submit(seller: string, evidenceUrl: string) {
      requires(evidenceUrl.trim() !== "", "INVALID", "Bukti tidak boleh kosong");
      requires(!(await t.all()).some((v) => v.seller === seller && (v.status === "PENDING" || v.status === "APPROVED")), "CONFLICT", "Sudah ada pengajuan PENDING atau APPROVED");
      return (await t.insert({ id: newId(), seller, status: "PENDING", evidenceUrl, submittedAt: now() })).id;
    },
    async uploadDocument(seller: string, contentType: string, data: Uint8Array) {
      requires(data.length > 0, "INVALID", "Berkas tidak boleh kosong");
      return (await docs.insert({ id: newId(), seller, contentType, data, createdAt: now() })).id;
    },
    async document(documentId: string) {
      const d = await docs.get(documentId);
      requires(d, "NOT_FOUND", "Dokumen tidak ada");
      return d;
    },
    async removeBySeller(seller: string) {
      for (const d of await docs.all()) if (d.seller === seller) await docs.remove(d.id);
    },
    async approve(verificationId: string, reviewer: string) {
      await pending(verificationId);
      await t.update(verificationId, { status: "APPROVED", reviewedBy: reviewer, reviewedAt: now() });
    },
    async reject(verificationId: string, reviewer: string, reason: string) {
      await pending(verificationId);
      requires(reason.trim() !== "", "INVALID", "Alasan tidak boleh kosong");
      await t.update(verificationId, { status: "REJECTED", rejectionReason: reason, reviewedBy: reviewer, reviewedAt: now() });
    },
    async status(seller: string): Promise<VStatus | "UNVERIFIED"> { return (await latest(seller))?.status ?? "UNVERIFIED"; },
    async list(statusFilter?: string) {
      return (await t.all()).filter((v) => !statusFilter || v.status === statusFilter);
    },
    async approvedSellers(sellers: string[]) {
      const out: string[] = [];
      for (const s of sellers) if ((await latest(s))?.status === "APPROVED") out.push(s);
      return out;
    },
  };
}
export type SellerVerification = ReturnType<typeof createSellerVerification>;

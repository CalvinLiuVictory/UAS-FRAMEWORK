import { z } from "zod";

/** Pembantu bersama untuk semua berkas route per-concept. Milik tim (perubahan lewat PR dan persetujuan Calvin). */
export const bool = z.enum(["true", "false"]).transform((v) => v === "true");
export const money = z.number().int().positive().max(1_000_000_000);
export const productBody = z.object({
  title: z.string().trim().min(1), description: z.string().default(""), priceIdr: money,
  stock: z.number().int().min(0).max(1_000_000), imageUrl: z.string().default(""), categoryIds: z.array(z.string()).default([]),
});
export const handover = z.enum(["MEETING_POINT", "ADDRESS"]);
export const BUYER = ["BUYER"] as const, SELLER = ["SELLER"] as const, ADMIN = ["ADMIN"] as const;
export const ok = (data?: unknown) => ({ status: 200, data });
export const created = (data?: unknown) => ({ status: 201, data });
export const none = () => ({ status: 204 });

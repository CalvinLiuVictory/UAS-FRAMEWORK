"use client";
import { useSyncExternalStore } from "react";
import { api } from "./client-api";

export interface NotifItem { id: string; kind: string; orderId?: string; readAt: string | null; createdAt: string }
interface State { items: NotifItem[]; unread: number }
const EMPTY: State = { items: [], unread: 0 };
let state: State = EMPTY;
const subs = new Set<() => void>();
const set = (s: State) => { state = s; subs.forEach((f) => f()); };

/** Satu sumber data notifikasi untuk lonceng, tanda merah di navigasi, dan tab Pesanan masuk. */
export function useNotifs() {
  return useSyncExternalStore((f) => { subs.add(f); return () => { subs.delete(f); }; }, () => state, () => EMPTY);
}
export async function refreshNotifs() {
  try { const d = await api<State>("/api/notifications"); set({ items: d.items, unread: d.unread }); } catch { /* diam */ }
}
export async function markAllNotifsRead() {
  try { await api("/api/notifications/read-all", { method: "POST" }); } catch { /* diam */ }
  await refreshNotifs();
}
export function clearNotifs() { set(EMPTY); }

const FOR: Record<"BUYER" | "SELLER", string[]> = {
  SELLER: ["ORDER_PLACED", "PAYMENT_REPORTED", "ORDER_RECEIVED", "ORDER_CANCELLED"],
  BUYER: ["ORDER_ACCEPTED", "ORDER_READY", "PAYMENT_CONFIRMED", "ORDER_CANCELLED"],
};
/** Jumlah kejadian pesanan yang belum dilihat untuk peran ini (pesanan masuk, barang siap, pembayaran, dibatalkan). */
export function orderBadge(role: string | null | undefined, items: NotifItem[]) {
  if (role !== "BUYER" && role !== "SELLER") return 0;
  return items.filter((n) => !n.readAt && FOR[role].includes(n.kind)).length;
}

/** Cuplikan keadaan saat ini (untuk mendeteksi ada tidaknya perubahan). */
export function notifSnapshot() { return { n: state.items.length, u: state.unread, first: state.items[0]?.id ?? null }; }

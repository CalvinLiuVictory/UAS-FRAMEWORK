"use client";
import Link from "next/link";
import { useEffect, useState } from "react";
import { Async, EmptyState, Field, Skeleton, useToast } from "@/components/ui";
import { PayPanel } from "@/components/pay-panel";
import { StarInput } from "@/components/stars";
import { api, ApiError, idr, STATUS_LABEL, useApi } from "@/lib/client-api";
import { useLang, useT } from "@/lib/i18n";
import { markAllNotifsRead, orderBadge, useNotifs } from "@/lib/notif-store";

interface Order { id: string; status: string; totalIdr: number; handoverType: string; placedAt: string; paymentMethod: "COD" | "TRANSFER_SIM" | "QRIS_SIM"; paymentStatus: "UNPAID" | "REPORTED" | "CONFIRMED" }
interface Detail extends Order { items: { id: string; item: string; titleSnapshot: string; unitPriceIdr: number; quantity: number }[] }

function Items({ id, canReview, toast }: { id: string; canReview: boolean; toast: (m: string, bad?: boolean) => void }) {
  const t = useT();
  const d = useApi<Detail>(`/api/orders/${id}`);
  const [form, setForm] = useState<string | null>(null);
  const [rating, setRating] = useState(5);
  const [comment, setComment] = useState("");
  const [reviewed, setReviewed] = useState<string[]>([]);
  async function submit(itemId: string, product: string) {
    try { await api("/api/reviews", { method: "POST", body: { orderItemId: itemId, productId: product, rating, comment } }); setReviewed((r) => [...r, itemId]); setForm(null); toast(t("Ulasan terkirim")); }
    catch (e) { if (e instanceof ApiError && e.status === 409) { setReviewed((r) => [...r, itemId]); setForm(null); toast(t("Barang ini sudah diulas")); } else toast(t(e instanceof ApiError ? e.message : "Gagal"), true); }
  }
  return (
    <Async s={d} skeleton={<Skeleton rows={1} h={48} />}>
      {(o) => (
        <ul style={{ listStyle: "none", padding: 0, margin: "12px 0 0" }}>
          {o.items.map((i) => (
            <li key={i.id} style={{ padding: "8px 0", borderTop: "1px solid var(--line)" }}>
              <div className="row between"><span>{i.quantity} × {i.titleSnapshot}</span><span>{idr(i.unitPriceIdr * i.quantity)}</span></div>
              {canReview && !reviewed.includes(i.id) && form !== i.id && <button className="linklike" onClick={() => { setForm(i.id); setRating(5); setComment(""); }}>{t("Tulis ulasan")}<span className="sr-only"> {i.titleSnapshot}</span></button>}
              {reviewed.includes(i.id) && <span className="badge verified">{t("Sudah diulas")}</span>}
              {form === i.id && (
                <form onSubmit={(e) => { e.preventDefault(); submit(i.id, i.item); }} style={{ marginTop: 8 }}>
                  <StarInput value={rating} onChange={setRating} label={t("Penilaian (klik bintang)")} />
                  <Field id={`c-${i.id}`} label={t("Komentar")}><textarea id={`c-${i.id}`} value={comment} onChange={(e) => setComment(e.target.value)} /></Field>
                  <div className="row"><button className="btn small">{t("Kirim ulasan")}</button><button type="button" className="btn small secondary" onClick={() => setForm(null)}>{t("Batal")}</button></div>
                </form>
              )}
            </li>
          ))}
        </ul>
      )}
    </Async>
  );
}

export function PaymentBadge({ method, status }: { method: Order["paymentMethod"]; status: Order["paymentStatus"] }) {
  const t = useT();
  const how = t(method === "COD" ? "Bayar di tempat (COD)" : method === "QRIS_SIM" ? "QRIS (simulasi)" : "Transfer (simulasi)");
  if (method === "COD") return <span className="badge community">{how}</span>; // COD tidak punya konfirmasi pembayaran
  const cls = status === "CONFIRMED" ? "badge verified" : status === "REPORTED" ? "badge status" : "badge community";
  const label = status === "CONFIRMED" ? "Pembayaran terkonfirmasi" : status === "REPORTED" ? "Menunggu konfirmasi penjual" : "Belum dibayar";
  return <><span className="muted">{how}</span> · <span className={cls}>{t(label)}</span></>;
}

/** Langkah pesanan. COD tidak punya langkah pembayaran. */
function OrderSteps({ o }: { o: Order }) {
  const t = useT();
  const cod = o.paymentMethod === "COD";
  const steps = ["Dipesan", ...(cod ? [] : ["Dibayar"]), "Diproses", "Siap diambil", "Selesai"];
  const reached: Record<string, string> = { PENDING: !cod && o.paymentStatus === "CONFIRMED" ? "Dibayar" : "Dipesan", ACCEPTED: "Diproses", READY: "Siap diambil", RECEIVED: "Selesai" };
  const current = steps.indexOf(reached[o.status]);
  if (current < 0) return null; // dibatalkan
  return (
    <ol className="steps" aria-label={t("Langkah pesanan")}>
      {steps.map((s, i) => <li key={s} className={i < current ? "done" : undefined} aria-current={i === current ? "step" : undefined}>{i < current && <span aria-hidden="true">✓ </span>}{t(s)}</li>)}
    </ol>
  );
}

export function OrdersView() {
  const unseen = orderBadge("BUYER", useNotifs().items);
  useEffect(() => { if (unseen > 0) void markAllNotifsRead(); }, [unseen]);
  const t = useT();
  const lang = useLang();
  const [status, setStatus] = useState("");
  const orders = useApi<{ items: Order[] }>(`/api/orders?pageSize=50${status ? `&status=${status}` : ""}`);
  const [open, setOpen] = useState<string | null>(null);
  const toast = useToast();
  const act = async (id: string, action: "cancel" | "received" | "payment/report") => {
    try { await api(`/api/orders/${id}/${action}`, { method: "POST" }); toast.show(t(action === "cancel" ? "Pesanan dibatalkan, stok dikembalikan" : action === "received" ? "Pesanan ditandai diterima" : "Pembayaran dilaporkan, menunggu konfirmasi penjual")); orders.reload(); }
    catch (e) { toast.show(t(e instanceof ApiError ? e.message : "Gagal"), true); }
  };
  return (
    <>
      <div className="row between"><h1>{t("Pesanan saya")}</h1>
        <div className="field" style={{ margin: 0 }}><label htmlFor="st">{t("Status")}</label>
          <select id="st" value={status} onChange={(e) => setStatus(e.target.value)}><option value="">{t("Semua")}</option>{["PENDING", "ACCEPTED", "READY", "RECEIVED", "CANCELLED"].map((s) => <option key={s} value={s}>{t(STATUS_LABEL[s])}</option>)}</select></div>
      </div>
      <Async s={orders} empty={(d) => (d.items.length === 0 ? <EmptyState title={t("Belum ada pesanan")}><p>{t("Pesanan Anda akan muncul di sini.")}</p><Link className="btn" href="/catalog">{t("Mulai belanja")}</Link></EmptyState> : null)}>
        {(d) => d.items.map((o) => (
          <article key={o.id} className="card" aria-label={t("Pesanan {id}", { id: o.id.slice(0, 8) })}>
            <div className="row between">
              <div><strong>#{o.id.slice(0, 8)}</strong> <span className="muted">{new Date(o.placedAt).toLocaleDateString(lang === "en" ? "en-GB" : "id-ID", { day: "numeric", month: "short", year: "numeric" })}</span></div>
              <span className="badge status">{t(STATUS_LABEL[o.status])}</span>
            </div>
            <p style={{ margin: "8px 0" }}>{t(o.handoverType === "MEETING_POINT" ? "Ambil di titik temu" : "Dikirim ke alamat")} · <strong>{idr(o.totalIdr)}</strong></p>
            <p style={{ margin: "0 0 8px" }}><PaymentBadge method={o.paymentMethod} status={o.paymentStatus} /></p>
            <OrderSteps o={o} />
            {o.paymentMethod !== "COD" && o.paymentStatus === "UNPAID" && (o.status === "PENDING" || o.status === "ACCEPTED" || o.status === "READY") && (
              <div className="pay-box">
                <PayPanel orderId={o.id} totalIdr={o.totalIdr} method={o.paymentMethod} />
                <p className="hint" style={{ margin: 0 }}>{t("Penjual memproses pesanan setelah pembayaran dikonfirmasi.")}</p>
                <button className="btn small" onClick={() => act(o.id, "payment/report")}>{t("Saya sudah bayar")}</button>
              </div>
            )}
            <div className="row">
              <button className="btn small secondary" aria-expanded={open === o.id} onClick={() => setOpen(open === o.id ? null : o.id)}>{t(open === o.id ? "Sembunyikan barang" : "Lihat barang")}</button>
              {(o.status === "PENDING" || o.status === "ACCEPTED") && <button className="btn small danger" onClick={() => act(o.id, "cancel")}>{t("Batalkan")}</button>}
              {o.status === "READY" && <button className="btn small" onClick={() => act(o.id, "received")}>{t("Sudah saya terima")}</button>}
            </div>
            {open === o.id && <Items id={o.id} canReview={o.status === "RECEIVED"} toast={toast.show} />}
          </article>
        ))}
      </Async>
      {toast.node}
    </>
  );
}

"use client";
import { useState } from "react";
import { Async, EmptyState, Field, Skeleton, useToast } from "@/components/ui";
import { api, ApiError, STATUS_LABEL, useApi } from "@/lib/client-api";
import { useLang, useT } from "@/lib/i18n";

interface Promo { id: string; listing: string; status: string; startsAt: string; endsAt: string }
interface P { id: string; title: string; status: string }

export function PromotionsView() {
  const t = useT();
  const lang = useLang();
  const fmt = (d: string) => new Date(d).toLocaleDateString(lang === "en" ? "en-GB" : "id-ID", { day: "numeric", month: "short" });
  const promos = useApi<{ items: Promo[]; setting: { totalSlots: number; smallSellerSharePercent: number } }>("/api/promotions");
  const products = useApi<P[]>("/api/seller/products?status=ACTIVE");
  const [listing, setListing] = useState("");
  const [days, setDays] = useState("7");
  const toast = useToast();
  const ptitle = (id: string) => products.data?.find((p) => p.id === id)?.title ?? `#${id.slice(0, 8)}`;
  async function apply(e: React.FormEvent) {
    e.preventDefault();
    try { await api("/api/promotions", { method: "POST", body: { listingId: listing, durationDays: Number(days) } }); toast.show(t("Promosi aktif")); promos.reload(); }
    catch (er) { toast.show(er instanceof ApiError ? (er.status === 409 ? t("Tidak bisa dipromosikan: {msg}", { msg: t(er.message) }) : t(er.message)) : t("Gagal"), true); }
  }
  return (
    <>
      <h1>{t("Promosi saya")}</h1>
      <p className="muted">{t("Promosi tampil dengan label “Promosi” di Beranda dan Katalog. Slot dibagi adil, sebagian dicadangkan untuk penjual kecil.")}</p>
      <section className="card" aria-labelledby="h-new">
        <h2 id="h-new">{t("Ajukan promosi")}</h2>
        <form onSubmit={apply} className="filters">
          <Field id="pl" label={t("Produk")}><select id="pl" value={listing} onChange={(e) => setListing(e.target.value)} required><option value="">{t("Pilih produk aktif")}</option>{products.data?.map((p) => <option key={p.id} value={p.id}>{p.title}</option>)}</select></Field>
          <Field id="pd" label={t("Durasi (hari)")}><input id="pd" type="number" min={1} value={days} onChange={(e) => setDays(e.target.value)} required /></Field>
          <button className="btn" disabled={!listing}>{t("Aktifkan promosi")}</button>
        </form>
      </section>
      <section style={{ marginTop: 24 }} aria-labelledby="h-list">
        <h2 id="h-list">{t("Promosi Anda")}</h2>
        <Async s={promos} skeleton={<Skeleton />} empty={(d) => (d.items.length === 0 ? <EmptyState title={t("Belum ada promosi")} /> : null)}>
          {(d) => (
            <div className="table-wrap"><table>
              <caption className="sr-only">{t("Promosi Anda")}</caption>
              <thead><tr><th scope="col">{t("Produk")}</th><th scope="col">{t("Periode")}</th><th scope="col">{t("Status")}</th><th scope="col">{t("Aksi")}</th></tr></thead>
              <tbody>{d.items.map((p) => (
                <tr key={p.id}><td>{ptitle(p.listing)}</td><td>{t("{from} sampai {to}", { from: fmt(p.startsAt), to: fmt(p.endsAt) })}</td><td><span className="badge status">{t(STATUS_LABEL[p.status])}</span></td>
                  <td>{p.status === "ACTIVE" && <button className="linklike" onClick={async () => { await api(`/api/promotions/${p.id}`, { method: "DELETE" }); toast.show(t("Promosi dibatalkan")); promos.reload(); }}>{t("Batalkan")}<span className="sr-only"> {t("promosi {title}", { title: ptitle(p.listing) })}</span></button>}</td></tr>))}</tbody>
            </table></div>
          )}
        </Async>
      </section>
      {toast.node}
    </>
  );
}

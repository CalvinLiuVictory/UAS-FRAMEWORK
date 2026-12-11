"use client";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Async, EmptyState, Skeleton, useToast } from "@/components/ui";
import { SafeImage } from "@/components/safe-image";
import { Stars } from "@/components/stars";
import { api, ApiError, idr, useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

interface P { id: string; title: string; description: string; priceIdr: number; stock: number; imageUrl?: string; status: string }
interface Review { id: string; rating: number; comment: string; reply?: string; createdAt: string }

export function ProductView({ id, role }: { id: string; role: "BUYER" | "SELLER" | "ADMIN" | null }) {
  const t = useT();
  const router = useRouter();
  const p = useApi<P>(`/api/products/${id}`);
  const reviews = useApi<Review[]>(`/api/products/${id}/reviews`);
  const [qty, setQty] = useState(1);
  const toast = useToast();
  async function add() {
    if (!role) return router.push(`/login?next=${encodeURIComponent(`/products/${id}`)}`);
    try { await api("/api/cart/items", { method: "POST", body: { itemId: id, quantity: qty } }); toast.show(t("Ditambahkan ke keranjang")); router.refresh(); }
    catch (e) { toast.show(e instanceof ApiError ? (e.status === 409 ? t("Stok tidak cukup.") : t(e.message)) : t("Gagal menambah"), true); }
  }
  return (
    <>
      <Async s={p} skeleton={<Skeleton rows={1} h={320} />}>
        {(d) => d.status !== "ACTIVE" ? <EmptyState title={t("Produk tidak tersedia")}><p>{t("Produk ini diarsipkan atau diturunkan.")}</p></EmptyState> : (
          <div className="two">
            <div className="pcard"><div className="img" style={{ aspectRatio: "1" }}>{d.imageUrl ? <SafeImage src={d.imageUrl} alt={d.title} sizes="(max-width: 700px) 100vw, 600px" /> : <span aria-hidden="true">{d.title.slice(0, 1).toUpperCase()}</span>}</div></div>
            <div>
              <h1>{d.title}</h1>
              <p className="price" style={{ fontSize: 28 }}>{idr(d.priceIdr)}</p>
              <p>{d.description || <span className="muted">{t("Penjual belum menulis deskripsi.")}</span>}</p>
              <p>{d.stock > 0 ? <span className="badge verified">{t("Stok tersedia: {n}", { n: d.stock })}</span> : <span className="badge bad">{t("Stok habis")}</span>}</p>
              {role !== "SELLER" && role !== "ADMIN" && (
                <div className="row">
                  <div className="field" style={{ margin: 0, width: 110 }}>
                    <label htmlFor="qty">{t("Jumlah")}</label>
                    <input id="qty" type="number" min={1} max={Math.max(1, d.stock)} value={qty} onChange={(e) => setQty(Math.max(1, Number(e.target.value) || 1))} />
                  </div>
                  <button className="btn" style={{ alignSelf: "flex-end" }} disabled={d.stock <= 0} onClick={add}>{t("Tambah ke keranjang")}</button>
                </div>
              )}
              {!role && <p className="hint" style={{ marginTop: 12 }}>{t("Anda akan diminta masuk terlebih dahulu.")}</p>}
            </div>
          </div>
        )}
      </Async>
      {!p.loading && <section style={{ marginTop: 32 }} aria-labelledby="rev-h">
        <h2 id="rev-h">{t("Ulasan")}</h2>
        <Async s={reviews} skeleton={<Skeleton rows={2} />} empty={(r) => (r.length === 0 ? <EmptyState title={t("Belum ada ulasan")}><p>{t("Ulasan muncul setelah pembeli menerima barang.")}</p></EmptyState> : null)}>
          {(r) => <ul style={{ listStyle: "none", padding: 0 }}>{r.map((x) => (
            <li key={x.id} className="card"><Stars value={x.rating} size={18} /><p style={{ margin: "4px 0 0" }}>{x.comment || <span className="muted">{t("Tanpa komentar")}</span>}</p>{x.reply && <div className="reply"><strong>{t("Balasan penjual")}</strong><p style={{ margin: 0 }}>{x.reply}</p></div>}</li>
          ))}</ul>}
        </Async>
      </section>}
      {toast.node}
    </>
  );
}

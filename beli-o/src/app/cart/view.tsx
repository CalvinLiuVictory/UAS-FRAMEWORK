"use client";
import Link from "next/link";
import { useEffect, useState } from "react";
import { Async, EmptyState, Skeleton, useToast } from "@/components/ui";
import { api, ApiError, idr, useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

interface Line { id: string; item: string; quantity: number }
interface P { id: string; title: string; priceIdr: number; stock: number; status: string }

export function CartView() {
  const t = useT();
  const cart = useApi<{ items: Line[] }>("/api/cart");
  const [products, setProducts] = useState<Record<string, P>>({});
  const toast = useToast();
  useEffect(() => {
    const items = cart.data?.items ?? [];
    Promise.all(items.map((i) => api<P>(`/api/products/${i.item}`).catch(() => null))).then((ps) => setProducts(Object.fromEntries(ps.filter((p): p is P => !!p).map((p) => [p.id, p]))));
  }, [cart.data]);
  const run = async (fn: () => Promise<unknown>) => {
    try { await fn(); cart.reload(); } catch (e) { toast.show(e instanceof ApiError ? t(e.message) : t("Gagal"), true); }
  };
  return (
    <>
      <ol className="steps" aria-label={t("Langkah belanja")}><li aria-current="step">1 {t("Keranjang")}</li><li>2 {t("Checkout")}</li><li>3 {t("Selesai")}</li></ol>
      <h1>{t("Keranjang")}</h1>
      <Async s={cart} skeleton={<Skeleton />} empty={(d) => (d.items.length === 0 ? <EmptyState title={t("Keranjang kosong")}><p>{t("cart.emptyHint")}</p><Link className="btn" href="/catalog">{t("Lihat katalog")}</Link></EmptyState> : null)}>
        {(d) => {
          const total = d.items.reduce((s, l) => s + (products[l.item]?.priceIdr ?? 0) * l.quantity, 0);
          const blocked = d.items.some((l) => products[l.item] && (products[l.item].status !== "ACTIVE" || products[l.item].stock < l.quantity));
          return (
            <div className="two">
              <div className="table-wrap">
                <table>
                  <caption className="sr-only">{t("Isi keranjang")}</caption>
                  <thead><tr><th scope="col">{t("Produk")}</th><th scope="col" className="num">{t("Harga")}</th><th scope="col">{t("Jumlah")}</th><th scope="col"><span className="sr-only">{t("Aksi")}</span></th></tr></thead>
                  <tbody>
                    {d.items.map((l) => {
                      const p = products[l.item];
                      return (
                        <tr key={l.id}>
                          <td>{p ? <Link href={`/products/${p.id}`}>{p.title}</Link> : <span className="muted">{t("Memuat…")}</span>}{p && (p.status !== "ACTIVE" || p.stock < l.quantity) && <div className="err">{p.status !== "ACTIVE" ? t("Produk tidak tersedia") : t("Stok tersisa {n}", { n: p.stock })}</div>}</td>
                          <td className="num">{p ? idr(p.priceIdr) : ""}</td>
                          <td><label className="sr-only" htmlFor={`q-${l.id}`}>{t("Jumlah")} {p?.title}</label><input id={`q-${l.id}`} type="number" min={1} defaultValue={l.quantity} style={{ width: 84 }}
                            onBlur={(e) => { const q = Number(e.target.value); if (q >= 1 && q !== l.quantity) run(() => api(`/api/cart/items/${l.id}`, { method: "PATCH", body: { quantity: q } })); }} /></td>
                          <td><button className="linklike" onClick={() => run(() => api(`/api/cart/items/${l.id}`, { method: "DELETE" }))}>{t("Hapus")}<span className="sr-only"> {p?.title}</span></button></td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
              <aside className="card" aria-label={t("Ringkasan")}>
                <h2>{t("Ringkasan")}</h2>
                <div className="totals"><div className="line"><span>{t("{n} barang", { n: d.items.length })}</span><span>{idr(total)}</span></div><p className="hint">{t("Biaya layanan dan ongkir dihitung di checkout.")}</p></div>
                <Link className="btn" aria-disabled={blocked} style={{ width: "100%", marginTop: 12 }} href={blocked ? "#" : "/checkout"} onClick={(e) => blocked && e.preventDefault()}>{t("cart.toCheckout")}</Link>
                <button className="btn secondary" style={{ width: "100%", marginTop: 8 }} onClick={() => run(() => api("/api/cart", { method: "DELETE" }))}>{t("cart.clear")}</button>
              </aside>
            </div>
          );
        }}
      </Async>
      {toast.node}
    </>
  );
}

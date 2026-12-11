"use client";
import Link from "next/link";
import { Async, EmptyState, ProductCard, type ProductView, Skeleton } from "@/components/ui";
import { useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

export function HomeView({ role, denied }: { role: "BUYER" | null; denied: boolean }) {
  const t = useT();
  const latest = useApi<{ items: ProductView[] }>("/api/products?pageSize=5");
  const recs = useApi<ProductView[]>(role === "BUYER" ? "/api/recommendations" : null);
  return (
    <>
      {denied && <div className="banner bad" role="alert">{t("Halaman itu tidak tersedia untuk peran Anda.")}</div>}
      <section className="hero" aria-labelledby="hero-h">
        <div>
          <h1 id="hero-h">{t("Belanja di komunitas kampus")}</h1>
          <p>{t("Beli dan jual barang dengan sesama mahasiswa, bertemu di titik temu kampus, tanpa ribet.")}</p>
          <Link className="btn" href="/catalog">{t("Lihat katalog")}</Link>
        </div>
        <div className="hero-art" aria-hidden="true"><span>Rp</span><span>✓</span><span>★</span><span>COD</span></div>
      </section>

      <section aria-labelledby="new-h">
        <div className="section-head"><h2 id="new-h">{t("Produk terbaru")}</h2><Link href="/catalog">{t("Lihat semua")}</Link></div>
        <Async s={latest} skeleton={<div className="grid">{[0, 1, 2, 3, 4].map((i) => <div key={i} className="skeleton" style={{ height: 260 }} />)}</div>}
          empty={(d) => (d.items.length === 0 ? <EmptyState title={t("Belum ada produk")}><p>{t("Produk pertama akan muncul di sini.")}</p></EmptyState> : null)}>
          {(d) => <div className="grid">{d.items.map((p) => <ProductCard key={p.id} p={p} />)}</div>}
        </Async>
      </section>

      {role === "BUYER" && (
        <section className="card" style={{ marginTop: 32 }} aria-labelledby="rec-h">
          <h2 id="rec-h">{t("Rekomendasi untuk Anda")}</h2>
          <Async s={recs} skeleton={<Skeleton rows={1} h={120} />}
            empty={(d) => (d.length === 0 ? (
              <>
                <p className="muted">{t("Belum ada rekomendasi. Rekomendasi hanya muncul jika Anda mengaktifkan personalisasi dan sudah punya riwayat belanja.")}</p>
                <Link className="btn secondary" href="/settings">{t("Atur di Pengaturan privasi")}</Link>
              </>
            ) : null)}>
            {(d) => <div className="grid">{d.map((p) => <ProductCard key={p.id} p={p} />)}</div>}
          </Async>
        </section>
      )}

      <section className="card" style={{ marginTop: 16 }}>
        <p style={{ margin: 0 }}><span className="badge verified">{t("✓ Terverifikasi")}</span> {t("Penjual kampus yang sudah diverifikasi admin.")}</p>
      </section>
    </>
  );
}

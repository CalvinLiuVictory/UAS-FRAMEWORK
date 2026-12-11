"use client";
import { useRouter, useSearchParams } from "next/navigation";
import { Async, EmptyState, Field, ProductCard, type ProductView } from "@/components/ui";
import { useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

const PAGE_SIZE = 15;

export function CatalogView({ loggedIn }: { loggedIn: boolean }) {
  const t = useT();
  const sp = useSearchParams();
  const router = useRouter();
  const page = Math.max(1, Number(sp.get("page") ?? 1));
  const qs = new URLSearchParams({ page: String(page), pageSize: String(PAGE_SIZE) });
  for (const k of ["q", "categoryId", "community", "verified"]) { const v = sp.get(k); if (v) qs.set(k, v); }
  const products = useApi<{ items: ProductView[] }>(`/api/products?${qs}`);
  const cats = useApi<{ id: string; name: string }[]>("/api/categories");
  const set = (patch: Record<string, string | null>) => {
    const n = new URLSearchParams(sp.toString());
    for (const [k, v] of Object.entries(patch)) { if (v) n.set(k, v); else n.delete(k); }
    if (!("page" in patch)) n.delete("page");
    router.replace(`/catalog?${n}`);
  };
  return (
    <>
      <h1>{t("Katalog")}</h1>
      <h2 className="sr-only">{t("Hasil pencarian")}</h2>
      <form className="filters card" role="search" aria-label={t("Saring produk")} onSubmit={(e) => { e.preventDefault(); set({ q: String(new FormData(e.currentTarget).get("q") ?? "") || null }); }}>
        <Field id="f-q" label={t("Kata kunci")}><input id="f-q" name="q" type="search" defaultValue={sp.get("q") ?? ""} placeholder={t("Cari produk")} /></Field>
        <Field id="f-cat" label={t("Kategori")}>
          <select id="f-cat" value={sp.get("categoryId") ?? ""} onChange={(e) => set({ categoryId: e.target.value || null })}>
            <option value="">{t("Semua kategori")}</option>
            {cats.data?.map((c) => <option key={c.id} value={c.id}>{t(c.name)}</option>)}
          </select>
        </Field>
        <div className="choice"><input id="f-ver" type="checkbox" checked={sp.get("verified") === "true"} onChange={(e) => set({ verified: e.target.checked ? "true" : null })} /><label htmlFor="f-ver">{t("Hanya penjual terverifikasi")}</label></div>
        {loggedIn && <div className="choice"><input id="f-com" type="checkbox" checked={sp.get("community") === "true"} onChange={(e) => set({ community: e.target.checked ? "true" : null })} /><label htmlFor="f-com">{t("Komunitas saya")}</label></div>}
        <button className="btn">{t("Cari")}</button>
      </form>

      <div aria-live="polite">
        <Async s={products} skeleton={<div className="grid">{Array.from({ length: 8 }, (_, i) => <div key={i} className="skeleton" style={{ height: 260 }} />)}</div>}
          empty={(d) => (d.items.length === 0 ? (
            <EmptyState title={t("Produk tidak ditemukan")}><p>{t("Coba kata kunci lain atau hapus filter.")}</p><button className="btn secondary" onClick={() => router.replace("/catalog")}>{t("Hapus filter")}</button></EmptyState>
          ) : null)}>
          {(d) => (
            <>
              <div className="grid">{d.items.map((p) => <ProductCard key={p.id} p={p} />)}</div>
              <nav className="row between" style={{ marginTop: 24 }} aria-label={t("Halaman")}>
                <button className="btn secondary" disabled={page <= 1} onClick={() => set({ page: String(page - 1) })}>{t("Sebelumnya")}</button>
                <span className="muted">{t("Halaman {n}", { n: page })}</span>
                <button className="btn secondary" disabled={d.items.length < PAGE_SIZE} onClick={() => set({ page: String(page + 1) })}>{t("Berikutnya")}</button>
              </nav>
            </>
          )}
        </Async>
      </div>
    </>
  );
}

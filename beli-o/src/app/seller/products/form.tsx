"use client";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { SafeImage } from "@/components/safe-image";
import { Field, Skeleton } from "@/components/ui";
import { api, ApiError, useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

interface P { title: string; description: string; priceIdr: number; stock: number; imageUrl?: string; categoryIds: string[] }

export function ProductForm({ id }: { id?: string }) {
  const t = useT();
  const router = useRouter();
  const cats = useApi<{ id: string; name: string }[]>("/api/categories");
  const existing = useApi<P>(id ? `/api/products/${id}` : null);
  const [f, setF] = useState({ title: "", description: "", priceIdr: "", stock: "", imageUrl: "", categoryIds: [] as string[] });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formErr, setFormErr] = useState<string>();
  const [busy, setBusy] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [imgErr, setImgErr] = useState<string>();
  useEffect(() => {
    const p = existing.data;
    if (p) setF({ title: p.title, description: p.description, priceIdr: String(p.priceIdr), stock: String(p.stock), imageUrl: p.imageUrl ?? "", categoryIds: p.categoryIds });
  }, [existing.data]);
  async function onPick(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    if (!file) return;
    setImgErr(undefined); setUploading(true);
    try {
      const fd = new FormData(); fd.append("file", file);
      const res = await fetch("/api/uploads", { method: "POST", body: fd });
      const j = (await res.json().catch(() => ({}))) as { url?: string; error?: string };
      if (!res.ok || !j.url) throw new Error(j.error ?? "Gagal mengunggah gambar");
      setF((cur) => ({ ...cur, imageUrl: j.url! }));
    } catch (err) { setImgErr(t(err instanceof Error ? err.message : "Gagal mengunggah gambar")); }
    finally { setUploading(false); e.target.value = ""; }
  }
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    const er: Record<string, string> = {};
    if (!f.title.trim()) er.title = t("Judul wajib diisi.");
    if (!(Number(f.priceIdr) > 0)) er.priceIdr = t("Harga harus lebih dari 0.");
    if (!(Number.isInteger(Number(f.stock)) && Number(f.stock) >= 0) || f.stock === "") er.stock = t("Stok minimal 0.");
    setErrors(er); setFormErr(undefined);
    if (Object.keys(er).length) return;
    setBusy(true);
    try {
      await api(id ? `/api/products/${id}` : "/api/products", { method: id ? "PATCH" : "POST", body: { ...f, priceIdr: Number(f.priceIdr), stock: Number(f.stock) } });
      router.push("/seller"); router.refresh();
    } catch (err) { setFormErr(t(err instanceof ApiError ? err.message : "Gagal menyimpan")); setBusy(false); }
  }
  if (id && existing.loading) return <Skeleton rows={4} h={56} />;
  return (
    <div className="card narrow" style={{ maxWidth: 640 }}>
      <h1>{t(id ? "Ubah produk" : "Tambah produk")}</h1>
      {formErr && <div className="banner bad" role="alert">{formErr}</div>}
      <form onSubmit={submit} noValidate>
        <Field id="title" label={t("Judul")} error={errors.title}><input id="title" value={f.title} onChange={(e) => setF({ ...f, title: e.target.value })} aria-describedby={errors.title ? "title-err" : undefined} aria-invalid={!!errors.title} /></Field>
        <Field id="desc" label={t("Deskripsi")}><textarea id="desc" value={f.description} onChange={(e) => setF({ ...f, description: e.target.value })} /></Field>
        <div className="row" style={{ alignItems: "flex-start" }}>
          <div style={{ flex: 1, minWidth: 160 }}><Field id="price" label={t("Harga (Rp)")} error={errors.priceIdr}><input id="price" type="number" min={1} value={f.priceIdr} onChange={(e) => setF({ ...f, priceIdr: e.target.value })} aria-describedby={errors.priceIdr ? "price-err" : undefined} aria-invalid={!!errors.priceIdr} /></Field></div>
          <div style={{ flex: 1, minWidth: 160 }}><Field id="stock" label={t("Stok")} error={errors.stock}><input id="stock" type="number" min={0} value={f.stock} onChange={(e) => setF({ ...f, stock: e.target.value })} aria-describedby={errors.stock ? "stock-err" : undefined} aria-invalid={!!errors.stock} /></Field></div>
        </div>
        <Field id="img" label={t("Gambar produk")} hint={t("Opsional. JPG, PNG, atau WebP, maksimal 4 MB.")} error={imgErr}>
          <input id="img" type="file" accept="image/jpeg,image/png,image/webp" onChange={onPick} disabled={uploading} aria-describedby="img-hint" />
        </Field>
        {uploading && <p className="hint" role="status">{t("Mengunggah…")}</p>}
        {f.imageUrl && !uploading && (
          <div className="row" style={{ alignItems: "center", marginBottom: 12 }}>
            <SafeImage src={f.imageUrl} alt={t("Pratinjau gambar")} width={96} height={96} style={{ objectFit: "cover", borderRadius: 8 }} />
            <button type="button" className="btn secondary" onClick={() => setF({ ...f, imageUrl: "" })}>{t("Hapus gambar")}</button>
          </div>
        )}
        <fieldset>
          <legend className="legend">{t("Kategori")}</legend>
          {cats.data?.map((c) => (
            <div className="choice" key={c.id}><input id={`c-${c.id}`} type="checkbox" checked={f.categoryIds.includes(c.id)} onChange={(e) => setF({ ...f, categoryIds: e.target.checked ? [...f.categoryIds, c.id] : f.categoryIds.filter((x) => x !== c.id) })} /><label htmlFor={`c-${c.id}`}>{t(c.name)}</label></div>
          ))}
        </fieldset>
        <div className="row"><button className="btn" disabled={busy || uploading}>{t(busy ? "Menyimpan…" : "Simpan")}</button><Link className="btn secondary" href="/seller">{t("Batal")}</Link></div>
      </form>
    </div>
  );
}

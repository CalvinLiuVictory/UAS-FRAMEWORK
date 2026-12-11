"use client";
import Link from "next/link";
import { useEffect, useState } from "react";
import { Async, EmptyState, Field, Skeleton, useToast } from "@/components/ui";
import { PaymentBadge } from "@/app/orders/view";
import { markAllNotifsRead, orderBadge, useNotifs } from "@/lib/notif-store";
import { Stars } from "@/components/stars";
import { api, ApiError, idr, STATUS_LABEL, useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

interface P { id: string; title: string; priceIdr: number; stock: number; status: string }
interface O { id: string; buyer: string; status: string; totalIdr: number; placedAt: string; paymentMethod: "COD" | "TRANSFER_SIM" | "QRIS_SIM"; paymentStatus: "UNPAID" | "REPORTED" | "CONFIRMED" }

interface Stats { completedOrders: number; earnedIdr: number; last30DaysIdr: number; openOrders: number; pendingIdr: number; rating: { avg: number; count: number }; products: { id: string; title: string; rating: { avg: number; count: number } }[] }

interface SellerReview { id: string; productTitle: string; rating: number; comment: string; reply: string; createdAt: string }

function ReviewItem({ r, onDone }: { r: SellerReview; onDone: () => void }) {
  const t = useT();
  const toast = useToast();
  const [open, setOpen] = useState(false);
  const [text, setText] = useState(r.reply);
  async function send(e: React.FormEvent) {
    e.preventDefault();
    try { await api(`/api/reviews/${r.id}/reply`, { method: "POST", body: { text } }); toast.show("Balasan terkirim"); setOpen(false); onDone(); }
    catch (er) { toast.show(er instanceof ApiError ? er.message : "Gagal", true); }
  }
  return (
    <li className="card">
      <div className="row between"><strong>{r.productTitle}</strong><Stars value={r.rating} size={16} /></div>
      <p style={{ margin: "8px 0" }}>{r.comment || <span className="muted">{t("Tanpa komentar")}</span>}</p>
      {r.reply && !open && <div className="reply"><strong>{t("Balasan Anda")}</strong><p style={{ margin: 0 }}>{r.reply}</p></div>}
      {open ? (
        <form onSubmit={send}>
          <Field id={`rp-${r.id}`} label={t("Balasan untuk pembeli")} hint={t("Maksimal 500 karakter.")}><textarea id={`rp-${r.id}`} rows={3} maxLength={500} value={text} onChange={(e) => setText(e.target.value)} /></Field>
          <div className="row"><button className="btn small">{t("Kirim balasan")}</button><button type="button" className="btn small secondary" onClick={() => setOpen(false)}>{t("Batal")}</button></div>
        </form>
      ) : <button className="btn small secondary" onClick={() => setOpen(true)}>{r.reply ? t("Ubah balasan") : t("Balas")}</button>}
      {toast.node}
    </li>
  );
}

/** Foto ponsel sering lebih dari 4 MB: perkecil di peramban (sisi panjang 1600 px, JPEG). */
async function shrinkImage(file: File): Promise<File> {
  const img = await createImageBitmap(file);
  const scale = Math.min(1, 1600 / Math.max(img.width, img.height));
  const canvas = document.createElement("canvas");
  canvas.width = Math.round(img.width * scale);
  canvas.height = Math.round(img.height * scale);
  const g = canvas.getContext("2d")!;
  g.fillStyle = "#fff"; // PNG transparan tidak jadi hitam
  g.fillRect(0, 0, canvas.width, canvas.height);
  g.drawImage(img, 0, 0, canvas.width, canvas.height);
  const blob = await new Promise<Blob | null>((done) => canvas.toBlob(done, "image/jpeg", 0.85));
  return blob ? new File([blob], "ktp.jpg", { type: "image/jpeg" }) : file;
}

export function SellerDashboard() {
  const t = useT();
  const stats = useApi<Stats>("/api/seller/stats");
  const [tab, setTab] = useState<"products" | "orders" | "reviews">("products");
  const fresh = orderBadge("SELLER", useNotifs().items);
  useEffect(() => { if (tab === "orders" && fresh > 0) void markAllNotifsRead(); }, [tab, fresh]);
  const reviews = useApi<SellerReview[]>("/api/seller/reviews");
  const ver = useApi<{ status: string }>("/api/verifications/me");
  const products = useApi<P[]>("/api/seller/products");
  const orders = useApi<{ items: O[] }>("/api/orders?pageSize=50");
  const [ktp, setKtp] = useState<{ file: File; url: string } | null>(null);
  const [sending, setSending] = useState(false);
  useEffect(() => () => { if (ktp) URL.revokeObjectURL(ktp.url); }, [ktp]);
  const [showForm, setShowForm] = useState(false);
  const [evErr, setEvErr] = useState<string>();
  const toast = useToast();
  const run = async (fn: () => Promise<unknown>, ok: string, reload: () => void) => {
    try { await fn(); toast.show(t(ok)); reload(); } catch (e) { toast.show(t(e instanceof ApiError ? e.message : "Gagal"), true); }
  };
  async function pickKtp(e: React.ChangeEvent<HTMLInputElement>) {
    const f = e.target.files?.[0];
    setEvErr(undefined);
    if (!f) return setKtp(null);
    try { const file = await shrinkImage(f); setKtp({ file, url: URL.createObjectURL(file) }); }
    catch { setKtp(null); setEvErr(t("Berkas bukan gambar yang bisa dibaca.")); }
  }
  async function submitEvidence(e: React.FormEvent) {
    e.preventDefault();
    if (!ktp) return setEvErr(t("Foto KTP wajib dipilih."));
    const body = new FormData();
    body.set("file", ktp.file);
    setSending(true);
    // Form tetap terbuka bila gagal, supaya foto tidak perlu dipilih ulang.
    await run(() => api("/api/verifications", { method: "POST", body }), "Pengajuan dikirim", () => { setShowForm(false); setKtp(null); ver.reload(); });
    setSending(false);
  }
  return (
    <>
      <div className="row between"><h1>{t("Dashboard penjual")}</h1><Link className="btn" href="/seller/products/new">{t("+ Tambah produk")}</Link></div>
      <Async s={stats} skeleton={<Skeleton rows={1} h={96} />}>
        {(s) => (
          <section aria-label={t("Ringkasan penghasilan")} className="stats">
            <div className="stat s1"><span>{t("Total penghasilan")}</span><strong>{idr(s.earnedIdr)}</strong><small>{t("{n} pesanan selesai", { n: s.completedOrders })}</small></div>
            <div className="stat s2"><span>{t("30 hari terakhir")}</span><strong>{idr(s.last30DaysIdr)}</strong><small>{t("Biaya layanan tidak dihitung")}</small></div>
            <div className="stat s3"><span>{t("Menunggu selesai")}</span><strong>{idr(s.pendingIdr)}</strong><small>{t("{n} pesanan berjalan", { n: s.openOrders })}</small></div>
            <div className="stat s4"><span>{t("Rating toko")}</span><strong>{s.rating.count ? s.rating.avg.toFixed(1) : "-"}</strong><small><Stars value={s.rating.avg} count={s.rating.count} size={14} /></small></div>
          </section>
        )}
      </Async>
      {!ver.loading && !stats.loading && (<>
      <section className="card" aria-labelledby="h-ver" style={{ marginTop: 16 }}>
        <div className="row between">
          <div>
            <h2 id="h-ver" style={{ fontSize: 20 }}>{t("Status verifikasi")}</h2>
            <Async s={ver} skeleton={<Skeleton rows={1} h={24} />}>
              {(v) => (
                <p style={{ margin: 0 }}>
                  {v.status === "APPROVED" ? <span className="badge verified">✓ {t("Terverifikasi")}</span> : <span className={`badge ${v.status === "REJECTED" ? "bad" : "status"}`}>{t(STATUS_LABEL[v.status])}</span>}
                  {v.status === "UNVERIFIED" && <span className="muted"> {t("Penjual terverifikasi mendapat badge di katalog.")}</span>}
                  {v.status === "PENDING" && <span className="muted"> {t("Admin sedang memeriksa foto KTP Anda.")}</span>}
                  {v.status === "REJECTED" && <span className="muted"> {t("Anda bisa mengajukan ulang dengan foto yang lebih jelas.")}</span>}
                </p>
              )}
            </Async>
          </div>
          {(ver.data?.status === "UNVERIFIED" || ver.data?.status === "REJECTED") && !showForm && <button className="btn secondary" onClick={() => setShowForm(true)}>{t("Ajukan verifikasi")}</button>}
        </div>
        {showForm && (
          <form onSubmit={submitEvidence} style={{ marginTop: 16 }}>
            <div className="upload-box">
              <Field id="ev" label={t("Foto KTP")} error={evErr} hint={t("Pastikan nama dan NIK terbaca. Hanya admin dan Anda yang bisa melihat foto ini.")}><input id="ev" type="file" accept="image/jpeg,image/png,image/webp" onChange={pickKtp} aria-describedby={evErr ? "ev-err" : "ev-hint"} /></Field>
              {/* eslint-disable-next-line @next/next/no-img-element -- pratinjau lokal (blob:), tidak bisa dioptimalkan next/image */}
              {ktp && <img className="ktp-preview" src={ktp.url} alt={t("Pratinjau foto KTP")} />}
            </div>
            <div className="row"><button className="btn" disabled={sending}>{t(sending ? "Mengunggah…" : "Kirim pengajuan")}</button><button type="button" className="btn secondary" onClick={() => { setShowForm(false); setKtp(null); setEvErr(undefined); }}>{t("Batal")}</button></div>
          </form>
        )}
      </section>

      <div className="tabs" role="tablist" aria-label={t("Data penjual")} style={{ marginTop: 24 }}>
        <button role="tab" id="t-p" aria-selected={tab === "products"} aria-controls="pn-p" onClick={() => setTab("products")}>{t("Produk saya")}</button>
        <button role="tab" id="t-o" aria-selected={tab === "orders"} aria-controls="pn-o" onClick={() => setTab("orders")}>{t("Pesanan masuk")}{fresh > 0 && <><span className="count" aria-hidden="true">{fresh > 9 ? "9+" : fresh}</span><span className="sr-only">, {t("{n} baru", { n: fresh })}</span></>}</button>
        <button role="tab" id="t-r" aria-selected={tab === "reviews"} aria-controls="pn-r" onClick={() => setTab("reviews")}>{t("Ulasan pembeli")}</button>
      </div>
      {tab === "products" ? (
        <div role="tabpanel" id="pn-p" aria-labelledby="t-p">
          <Async s={products} skeleton={<Skeleton />} empty={(d) => (d.length === 0 ? <EmptyState title={t("Belum ada produk")}><p>{t("Tambahkan produk pertama Anda.")}</p><Link className="btn" href="/seller/products/new">{t("Tambah produk")}</Link></EmptyState> : null)}>
            {(d) => (
              <div className="table-wrap stack"><table>
                <caption className="sr-only">{t("Produk saya")}</caption>
                <thead><tr><th scope="col">{t("Produk")}</th><th scope="col" className="num">{t("Harga")}</th><th scope="col" className="num">{t("Stok")}</th><th scope="col">{t("Rating")}</th><th scope="col">{t("Status")}</th><th scope="col">{t("Aksi")}</th></tr></thead>
                <tbody>{d.map((p) => (
                  <tr key={p.id}>
                    <td data-label={t("Produk")}>{p.title}</td><td data-label={t("Harga")} className="num">{idr(p.priceIdr)}</td><td data-label={t("Stok")} className="num">{p.stock}</td>
                    <td data-label={t("Rating")}><Stars value={stats.data?.products.find((x) => x.id === p.id)?.rating.avg ?? 0} count={stats.data?.products.find((x) => x.id === p.id)?.rating.count ?? 0} size={14} /></td>
                    <td data-label={t("Status")}><span className="badge status">{t(p.stock <= 0 && p.status === "ACTIVE" ? "Habis" : STATUS_LABEL[p.status])}</span></td>
                    <td className="row" data-label={t("Aksi")}>
                      {p.status !== "TAKEN_DOWN" && <Link href={`/seller/products/${p.id}/edit`}>{t("Ubah")}<span className="sr-only"> {p.title}</span></Link>}
                      {p.status === "ACTIVE" && <button className="linklike" onClick={() => run(() => api(`/api/products/${p.id}/archive`, { method: "POST" }), "Produk diarsipkan", products.reload)}>{t("Arsipkan")}<span className="sr-only"> {p.title}</span></button>}
                      {p.status === "ARCHIVED" && <button className="linklike" onClick={() => run(() => api(`/api/products/${p.id}/unarchive`, { method: "POST" }), "Produk diaktifkan", products.reload)}>{t("Aktifkan")}<span className="sr-only"> {p.title}</span></button>}
                    </td>
                  </tr>))}</tbody>
              </table></div>
            )}
          </Async>
        </div>
      ) : tab === "reviews" ? (
        <div role="tabpanel" id="pn-r" aria-labelledby="t-r">
          <Async s={reviews} skeleton={<Skeleton />} empty={(d) => (d.length === 0 ? <EmptyState title={t("Belum ada ulasan")}><p>{t("Ulasan muncul setelah pembeli menerima barang.")}</p></EmptyState> : null)}>
            {(d) => <ul style={{ listStyle: "none", padding: 0 }}>{d.map((r) => <ReviewItem key={r.id} r={r} onDone={reviews.reload} />)}</ul>}
          </Async>
        </div>
      ) : (
        <div role="tabpanel" id="pn-o" aria-labelledby="t-o">
          <Async s={orders} skeleton={<Skeleton />} empty={(d) => (d.items.length === 0 ? <EmptyState title={t("Belum ada pesanan masuk")} /> : null)}>
            {(d) => (
              <div className="table-wrap stack"><table>
                <caption className="sr-only">{t("Pesanan masuk")}</caption>
                <thead><tr><th scope="col">{t("Pesanan")}</th><th scope="col" className="num">{t("Total")}</th><th scope="col">{t("Status")}</th><th scope="col">{t("Pembayaran")}</th><th scope="col">{t("Aksi")}</th></tr></thead>
                <tbody>{d.items.map((o) => (
                  <tr key={o.id}>
                    <td data-label={t("Pesanan")}>#{o.id.slice(0, 8)}</td><td data-label={t("Total")} className="num">{idr(o.totalIdr)}</td><td data-label={t("Status")}><span className="badge status">{t(STATUS_LABEL[o.status])}</span></td>
                    <td data-label={t("Pembayaran")}><PaymentBadge method={o.paymentMethod} status={o.paymentStatus} /></td>
                    <td className="row" data-label={t("Aksi")}>
                      {o.paymentStatus === "REPORTED" && o.status !== "CANCELLED" && <button className="btn small" onClick={() => run(() => api(`/api/orders/${o.id}/payment/confirm`, { method: "POST" }), "Pembayaran dikonfirmasi", orders.reload)}>{t("Konfirmasi pembayaran")}</button>}
                      {o.status === "PENDING" && (o.paymentMethod === "COD" || o.paymentStatus === "CONFIRMED") && <button className="btn small" onClick={() => run(() => api(`/api/orders/${o.id}/accept`, { method: "POST" }), "Pesanan diterima", orders.reload)}>{t("Terima")}</button>}
                      {o.status === "PENDING" && o.paymentMethod !== "COD" && o.paymentStatus === "UNPAID" && <span className="hint">{t("Menunggu pembayaran pembeli")}</span>}
                      {o.status === "ACCEPTED" && <button className="btn small" onClick={() => run(() => api(`/api/orders/${o.id}/ready`, { method: "POST" }), "Pesanan siap diambil", orders.reload)}>{t("Siap diambil")}</button>}
                      {(o.status === "PENDING" || o.status === "ACCEPTED") && <button className="btn small danger" onClick={() => run(() => api(`/api/orders/${o.id}/cancel`, { method: "POST" }), "Pesanan dibatalkan", orders.reload)}>{t("Batalkan")}</button>}
                    </td>
                  </tr>))}</tbody>
              </table></div>
            )}
          </Async>
          <p className="hint" style={{ marginTop: 12 }}>{t("Hanya data milik penjual ini yang tampil.")}</p>
        </div>
      )}
      </>)}
      {toast.node}
    </>
  );
}

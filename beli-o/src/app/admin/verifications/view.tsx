"use client";
import { useState } from "react";
import { Async, Confirm, EmptyState, Field, Skeleton, useToast } from "@/components/ui";
import { api, ApiError, idr, STATUS_LABEL, useApi } from "@/lib/client-api";
import { useLang, useT } from "@/lib/i18n";

interface V { id: string; seller: string; sellerName: string; sellerEmail: string; status: string; evidenceUrl: string; submittedAt: string; rejectionReason?: string }
interface P { id: string; title: string; priceIdr: number; seller: string }

/** Foto KTP tampil langsung; klik untuk ukuran penuh. Pengajuan lama berupa tautan tetap ditampilkan sebagai tautan. */
function Evidence({ v }: { v: V }) {
  const t = useT();
  if (v.evidenceUrl.startsWith("/api/verifications/documents/"))
    return (
      <a className="vthumb" href={v.evidenceUrl} target="_blank" rel="noreferrer">
        {/* eslint-disable-next-line @next/next/no-img-element -- butuh cookie sesi; optimizer next/image tidak mengirimnya */}
        <img src={v.evidenceUrl} alt={t("Foto KTP {name}", { name: v.sellerName })} />
        <span className="sr-only"> {t("(tab baru)")}</span>
      </a>
    );
  return (
    <div className="vthumb">
      {/^https?:\/\//.test(v.evidenceUrl) ? <a href={v.evidenceUrl} target="_blank" rel="noreferrer noopener">{t("Lihat bukti")}<span className="sr-only"> {t("(tab baru)")}</span></a> : v.evidenceUrl}
    </div>
  );
}

export function ModerationView() {
  const t = useT();
  const lang = useLang();
  const [filter, setFilter] = useState("PENDING");
  const [email, setEmail] = useState("");
  const vs = useApi<V[]>(`/api/admin/verifications?status=${filter}${email ? `&email=${encodeURIComponent(email)}` : ""}`);
  const [q, setQ] = useState("");
  const products = useApi<{ items: P[] }>(`/api/products?pageSize=20${q ? `&q=${encodeURIComponent(q)}` : ""}`);
  const [reject, setReject] = useState<V | null>(null);
  const [reason, setReason] = useState("");
  const [reasonErr, setReasonErr] = useState<string>();
  const [takedown, setTakedown] = useState<P | null>(null);
  const [tdReason, setTdReason] = useState("");
  const toast = useToast();
  const run = async (fn: () => Promise<unknown>, ok: string, then: () => void) => {
    try { await fn(); toast.show(t(ok)); then(); } catch (e) { toast.show(t(e instanceof ApiError ? e.message : "Gagal"), true); }
  };
  return (
    <>
      <h1>{t("Verifikasi dan moderasi")}</h1>
      <section aria-labelledby="h-v">
        <h2 id="h-v">{t("Pengajuan verifikasi penjual")}</h2>
        <form className="filters" role="search" onSubmit={(e) => { e.preventDefault(); setEmail(String(new FormData(e.currentTarget).get("email") ?? "").trim()); }}>
          <Field id="vf" label={t("Status")}><select id="vf" value={filter} onChange={(e) => setFilter(e.target.value)}>{["PENDING", "APPROVED", "REJECTED"].map((s) => <option key={s} value={s}>{t(STATUS_LABEL[s])}</option>)}</select></Field>
          <Field id="ve" label={t("Email penjual")}><input id="ve" name="email" type="search" autoComplete="off" /></Field><button className="btn">{t("Saring")}</button>
        </form>
        <Async s={vs} skeleton={<Skeleton />} empty={(d) => (d.length === 0 ? <EmptyState title={t("Tidak ada pengajuan")} /> : null)}>
          {(d) => (
            <ul className="vlist">{d.map((v) => (
              <li key={v.id} className="card vcard">
                <Evidence v={v} />
                <div>
                  <div className="row between"><h3>{v.sellerName}</h3><span className="badge status">{t(STATUS_LABEL[v.status])}</span></div>
                  <p className="vmeta">{v.sellerEmail}<br />{t("Diajukan")} {new Date(v.submittedAt).toLocaleDateString(lang === "en" ? "en-GB" : "id-ID", { day: "numeric", month: "short", year: "numeric" })}</p>
                  {v.rejectionReason && <p className="hint">{v.rejectionReason}</p>}
                  {v.status === "PENDING" && <div className="row">
                    <button className="btn small" onClick={() => run(() => api(`/api/admin/verifications/${v.id}/approve`, { method: "POST" }), "Penjual diverifikasi", vs.reload)}>{t("Setujui")}<span className="sr-only"> {v.sellerEmail}</span></button>
                    <button className="btn small danger" onClick={() => { setReject(v); setReason(""); setReasonErr(undefined); }}>{t("Tolak")}<span className="sr-only"> {v.sellerEmail}</span></button>
                  </div>}
                </div>
              </li>))}</ul>
          )}
        </Async>
      </section>

      <section style={{ marginTop: 32 }} aria-labelledby="h-m">
        <h2 id="h-m">{t("Moderasi produk")}</h2>
        <form className="filters" role="search" onSubmit={(e) => { e.preventDefault(); setQ(String(new FormData(e.currentTarget).get("q") ?? "")); }}>
          <Field id="mq" label={t("Cari produk")}><input id="mq" name="q" type="search" /></Field><button className="btn">{t("Cari")}</button>
        </form>
        <Async s={products} skeleton={<Skeleton />} empty={(d) => (d.items.length === 0 ? <EmptyState title={t("Tidak ada produk")} /> : null)}>
          {(d) => (
            <div className="table-wrap"><table>
              <caption className="sr-only">{t("Produk aktif")}</caption>
              <thead><tr><th scope="col">{t("Produk")}</th><th scope="col" className="num">{t("Harga")}</th><th scope="col">{t("Aksi")}</th></tr></thead>
              <tbody>{d.items.map((p) => (
                <tr key={p.id}><td>{p.title}</td><td className="num">{idr(p.priceIdr)}</td>
                  <td><button className="btn small danger" onClick={() => { setTakedown(p); setTdReason(""); }}>{t("Turunkan")}<span className="sr-only"> {p.title}</span></button></td></tr>))}</tbody>
            </table></div>
          )}
        </Async>
      </section>

      <CommunityForm toast={toast.show} />

      <Confirm open={!!reject} title={t("Tolak pengajuan")} confirmLabel={t("Tolak")} danger onCancel={() => setReject(null)}
        onConfirm={() => { if (!reason.trim()) return setReasonErr(t("Alasan wajib diisi.")); const id = reject!.id; run(() => api(`/api/admin/verifications/${id}/reject`, { method: "POST", body: { reason } }), "Pengajuan ditolak", () => { setReject(null); vs.reload(); }); }}>
        <Field id="rr" label={t("Alasan penolakan")} error={reasonErr}><textarea id="rr" value={reason} onChange={(e) => setReason(e.target.value)} aria-describedby={reasonErr ? "rr-err" : undefined} /></Field>
      </Confirm>
      <Confirm open={!!takedown} title={t("Turunkan produk")} confirmLabel={t("Turunkan")} danger onCancel={() => setTakedown(null)}
        onConfirm={() => { if (!tdReason.trim()) return; const id = takedown!.id; run(() => api(`/api/admin/products/${id}/takedown`, { method: "POST", body: { reason: tdReason } }), "Produk diturunkan dan promosinya diakhiri", () => { setTakedown(null); products.reload(); }); }}>
        <p>{t("Produk")} <strong>{takedown?.title}</strong> {t("akan disembunyikan dari katalog.")}</p>
        <Field id="tr" label={t("Alasan")}><textarea id="tr" value={tdReason} onChange={(e) => setTdReason(e.target.value)} required /></Field>
      </Confirm>
      {toast.node}
    </>
  );
}

function CommunityForm({ toast }: { toast: (m: string, bad?: boolean) => void }) {
  const t = useT();
  const [name, setName] = useState(""); const [loc, setLoc] = useState(""); const [domains, setDomains] = useState("");
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    try {
      await api("/api/admin/communities", { method: "POST", body: { name, location: loc, emailDomains: domains.split(",").map((d) => d.trim()).filter(Boolean) } });
      toast(t("Komunitas dibuat")); setName(""); setLoc(""); setDomains("");
    } catch (er) { toast(t(er instanceof ApiError ? (er.status === 409 ? "Nama atau domain sudah dipakai." : er.message) : "Gagal"), true); }
  }
  return (
    <section className="card" style={{ marginTop: 32 }} aria-labelledby="h-c">
      <h2 id="h-c">{t("Buat komunitas")}</h2>
      <form onSubmit={submit} className="filters">
        <Field id="cn" label={t("Nama")}><input id="cn" value={name} onChange={(e) => setName(e.target.value)} required /></Field>
        <Field id="cl" label={t("Lokasi")}><input id="cl" value={loc} onChange={(e) => setLoc(e.target.value)} required /></Field>
        <Field id="cd" label={t("Domain email")} hint={t("Pisahkan dengan koma, contoh: kampus.ac.id")}><input id="cd" value={domains} onChange={(e) => setDomains(e.target.value)} aria-describedby="cd-hint" /></Field>
        <button className="btn">{t("Buat")}</button>
      </form>
    </section>
  );
}

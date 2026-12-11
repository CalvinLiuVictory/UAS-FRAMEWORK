"use client";
import { useState } from "react";
import { Async, Field, Skeleton, useToast } from "@/components/ui";
import { api, ApiError, idr, useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

const iso = (d: Date) => d.toISOString().slice(0, 10);

export function AdminReports() {
  const t = useT();
  const [from, setFrom] = useState(iso(new Date(Date.now() - 30 * 86_400_000)));
  const [to, setTo] = useState(iso(new Date()));
  const dateErr = from > to ? t("Tanggal mulai harus sebelum tanggal akhir.") : undefined;
  const report = useApi<{ orderCount: number; totalIdr: number; activeSellers: number }>(dateErr ? null : `/api/admin/reports/orders?from=${from}&to=${to}T23:59:59`);
  const setting = useApi<{ totalSlots: number; smallSellerSharePercent: number }>("/api/admin/promotion-settings");
  const [share, setShare] = useState<string>();
  const [slots, setSlots] = useState<string>();
  const toast = useToast();
  async function save(e: React.FormEvent) {
    e.preventDefault();
    try {
      await api("/api/admin/promotion-settings", { method: "PATCH", body: { smallSellerSharePercent: Number(share ?? setting.data?.smallSellerSharePercent), totalSlots: Number(slots ?? setting.data?.totalSlots) } });
      toast.show(t("Pengaturan promosi disimpan")); setting.reload();
    } catch (er) { toast.show(t(er instanceof ApiError ? "Nilai di luar rentang yang diizinkan." : "Gagal"), true); }
  }
  return (
    <>
      <h1>{t("Laporan admin")}</h1>
      <section className="card" aria-labelledby="h-rep">
        <h2 id="h-rep">{t("Ringkasan pesanan")}</h2>
        <div className="filters">
          <Field id="from" label={t("Dari")} error={dateErr}><input id="from" type="date" value={from} onChange={(e) => setFrom(e.target.value)} aria-describedby={dateErr ? "from-err" : undefined} /></Field>
          <Field id="to" label={t("Sampai")}><input id="to" type="date" value={to} onChange={(e) => setTo(e.target.value)} /></Field>
        </div>
        {!dateErr && (
          <Async s={report} skeleton={<Skeleton rows={1} h={90} />}>
            {(r) => (
              <dl className="grid" style={{ margin: 0 }}>
                {[[t("Jumlah pesanan"), String(r.orderCount)], [t("Nilai pesanan selesai"), idr(r.totalIdr)], [t("Penjual aktif"), String(r.activeSellers)]].map(([k, v]) => (
                  <div key={k} className="card" style={{ margin: 0 }}><dt className="muted">{k}</dt><dd style={{ margin: 0, font: "800 28px var(--font-head)" }}>{v}</dd></div>
                ))}
              </dl>
            )}
          </Async>
        )}
      </section>
      {!report.loading && (
      <section className="card" aria-labelledby="h-set" style={{ marginTop: 24 }}>
        <h2 id="h-set">{t("Slot promosi")}</h2>
        <p className="muted">{t("Promosi aktif otomatis saat diajukan penjual. Admin hanya mengatur jumlah slot dan porsi untuk penjual kecil.")}</p>
        <Async s={setting} skeleton={<Skeleton rows={1} h={60} />}>
          {(s) => (
            <form onSubmit={save} className="filters">
              <Field id="sl" label={t("Total slot")}><input id="sl" type="number" min={0} value={slots ?? s.totalSlots} onChange={(e) => setSlots(e.target.value)} /></Field>
              <Field id="sh" label={t("Porsi penjual kecil (%)")}><input id="sh" type="number" min={0} max={100} value={share ?? s.smallSellerSharePercent} onChange={(e) => setShare(e.target.value)} /></Field>
              <button className="btn">{t("Simpan")}</button>
            </form>
          )}
        </Async>
      </section>
      )}
      {toast.node}
    </>
  );
}

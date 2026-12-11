"use client";
import Link from "next/link";
import { useEffect, useState } from "react";
import { Field, Skeleton, useToast } from "@/components/ui";
import { api, ApiError, idr, useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

interface Point { id: string; name: string; description: string }
interface Quote { seller: string; subtotalIdr: number; serviceFeeIdr: number; deliveryFeeIdr: number; totalIdr: number }

export function CheckoutView() {
  const t = useT();
  const points = useApi<Point[]>("/api/handover-points");
  const [mode, setMode] = useState<"MEETING_POINT" | "ADDRESS">("MEETING_POINT");
  const [pointId, setPointId] = useState("");
  const [address, setAddress] = useState("");
  const [note, setNote] = useState("");
  const [pay, setPay] = useState<"COD" | "TRANSFER_SIM" | "QRIS_SIM">("COD");
  const [quote, setQuote] = useState<Quote[] | null>(null);
  const [quoteErr, setQuoteErr] = useState<string>();
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState<string[]>();
  const [addrErr, setAddrErr] = useState<string>();
  const toast = useToast();

  useEffect(() => { if (points.data?.length && !pointId) setPointId(points.data[0].id); if (points.data && points.data.length === 0) setMode("ADDRESS"); }, [points.data, pointId]);
  useEffect(() => {
    setQuote(null); setQuoteErr(undefined);
    api<Quote[]>("/api/orders/quote", { method: "POST", body: { handoverType: mode } }).then(setQuote, (e) => setQuoteErr(e instanceof ApiError ? t(e.message) : t("Gagal menghitung biaya")));
  }, [mode, t]);

  async function place() {
    if (mode === "ADDRESS" && !address.trim()) return setAddrErr(t("Alamat wajib diisi untuk pengantaran."));
    setAddrErr(undefined); setBusy(true);
    try {
      const r = await api<{ orderIds: string[] }>("/api/orders", { method: "POST", body: { handoverType: mode, handoverPointId: mode === "MEETING_POINT" ? pointId : undefined, address: mode === "ADDRESS" ? address : undefined, note, paymentMethod: pay } });
      setDone(r.orderIds);
    } catch (e) { toast.show(e instanceof ApiError ? (e.status === 409 ? `${t("Tidak bisa membuat pesanan:")} ${t(e.message)}` : t(e.message)) : t("Gagal membuat pesanan"), true); }
    finally { setBusy(false); }
  }

  if (done) {
    return (
      <>
        <ol className="steps" aria-label={t("Langkah belanja")}><li>1 {t("Keranjang")}</li><li>2 {t("Checkout")}</li><li aria-current="step">3 {t("Selesai")}</li></ol>
        <div className="card narrow" role="status">
          <h1>{t("Pesanan dibuat")}</h1>
          <p>{t("{n} pesanan dikirim ke penjual. Anda tidak ditagih sebelum pesanan dikonfirmasi.", { n: done.length })}</p>
          {pay !== "COD" && <p>{t("Selesaikan pembayaran simulasi di halaman Pesanan saya, lalu tekan Saya sudah bayar.")}</p>}
          <Link className="btn" href="/orders">{t("Lihat pesanan saya")}</Link>
        </div>
      </>
    );
  }
  const total = quote?.reduce((s, q) => s + q.totalIdr, 0) ?? 0;
  const sum = (k: "subtotalIdr" | "serviceFeeIdr" | "deliveryFeeIdr") => quote?.reduce((s, q) => s + q[k], 0) ?? 0;
  return (
    <>
      <ol className="steps" aria-label={t("Langkah belanja")}><li>1 {t("Keranjang")}</li><li aria-current="step">2 {t("Checkout")}</li><li>3 {t("Selesai")}</li></ol>
      <h1>{t("Checkout")}</h1>
      <div className="two">
        <div>
          <section className="card" aria-labelledby="h-ho">
            <h2 id="h-ho">{t("Titik temu komunitas atau alamat")}</h2>
            {points.loading ? <Skeleton rows={2} h={40} /> : (
              <fieldset>
                <legend className="sr-only">{t("Cara serah terima")}</legend>
                {points.data?.map((p) => (
                  <div className="choice" key={p.id}>
                    <input id={`p-${p.id}`} type="radio" name="ho" checked={mode === "MEETING_POINT" && pointId === p.id} onChange={() => { setMode("MEETING_POINT"); setPointId(p.id); }} />
                    <label htmlFor={`p-${p.id}`}>{t("Titik temu COD:")} {p.name}{p.description ? <span className="muted"> ({p.description})</span> : null}</label>
                  </div>
                ))}
                {points.data?.length === 0 && <p className="hint">{t("Belum ada titik temu untuk komunitas Anda, pilih kirim ke alamat.")}</p>}
                <div className="choice"><input id="p-addr" type="radio" name="ho" checked={mode === "ADDRESS"} onChange={() => setMode("ADDRESS")} /><label htmlFor="p-addr">{t("Kirim ke alamat")}</label></div>
              </fieldset>
            )}
            {mode === "ADDRESS" && <Field id="addr" label={t("Alamat pengantaran")} error={addrErr}><textarea id="addr" value={address} onChange={(e) => setAddress(e.target.value)} aria-describedby={addrErr ? "addr-err" : undefined} aria-invalid={addrErr ? true : undefined} /></Field>}
            <Field id="note" label={t("Catatan untuk penjual")}><input id="note" value={note} onChange={(e) => setNote(e.target.value)} /></Field>
          </section>
          <section className="card" aria-labelledby="h-pay">
            <h2 id="h-pay">{t("Metode pembayaran")}</h2>
            <fieldset>
              <legend className="sr-only">{t("Metode pembayaran")}</legend>
              <div className="choice"><input id="pay-cod" type="radio" name="pay" checked={pay === "COD"} onChange={() => setPay("COD")} /><label htmlFor="pay-cod">{t("Bayar di tempat (COD)")}</label></div>
              <div className="choice"><input id="pay-qr" type="radio" name="pay" checked={pay === "QRIS_SIM"} onChange={() => setPay("QRIS_SIM")} /><label htmlFor="pay-qr">{t("QRIS (simulasi)")}</label></div>
              <div className="choice"><input id="pay-tr" type="radio" name="pay" checked={pay === "TRANSFER_SIM"} onChange={() => setPay("TRANSFER_SIM")} /><label htmlFor="pay-tr">{t("Transfer (simulasi)")}</label></div>
            </fieldset>
            {pay !== "COD" && <p className="hint">{t("Kode QR atau rekening demo muncul di halaman Pesanan saya setelah pesanan dibuat.")} {t("Penjual memproses pesanan setelah pembayaran dikonfirmasi.")}</p>}
          </section>
        </div>
        <aside className="card" aria-labelledby="h-sum">
          <h2 id="h-sum">{t("Rincian biaya")}</h2>
          {quoteErr ? <p className="err" role="alert">{quoteErr}</p> : !quote ? <Skeleton rows={3} h={24} /> : (
            <div className="totals">
              <div className="line"><span>{t("Barang")}</span><span>{idr(sum("subtotalIdr"))}</span></div>
              <div className="line"><span>{t("Biaya layanan")}{quote.length > 1 ? ` (${t("{n} pesanan", { n: quote.length })})` : ""}</span><span>{idr(sum("serviceFeeIdr"))}</span></div>
              <div className="line"><span>{t("Ongkir")}</span><span>{idr(sum("deliveryFeeIdr"))}</span></div>
              <div className="line grand"><span>{t("Total bayar")}</span><span>{idr(total)}</span></div>
            </div>
          )}
          <button className="btn" style={{ width: "100%", marginTop: 16 }} disabled={busy || !quote} onClick={place}>{busy ? t("Memproses…") : t("Buat pesanan")}</button>
          <p className="hint" style={{ marginTop: 12 }}>{t("Anda tidak ditagih sebelum pesanan dikonfirmasi.")}</p>
        </aside>
      </div>
      {toast.node}
    </>
  );
}

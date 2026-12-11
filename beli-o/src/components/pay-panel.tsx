"use client";
import { useEffect, useState } from "react";
import { idr } from "@/lib/client-api";
import { SafeImage } from "./safe-image";
import { useT } from "@/lib/i18n";

/** Petunjuk pembayaran SIMULASI: kode QR berisi teks demo, bukan kode QRIS sungguhan. Tidak ada uang yang berpindah. */
export function PayPanel({ orderId, totalIdr, method }: { orderId: string; totalIdr: number; method: "TRANSFER_SIM" | "QRIS_SIM" }) {
  const t = useT();
  const [src, setSrc] = useState<string>();
  useEffect(() => {
    if (method !== "QRIS_SIM") return;
    let live = true;
    import("qrcode").then((q) => q.toDataURL(`BELIO-SIMULASI|${orderId}|${totalIdr}`, { margin: 1, width: 224 })).then((u) => { if (live) setSrc(u); }, () => undefined);
    return () => { live = false; };
  }, [method, orderId, totalIdr]);
  return (
    <div className="pay-panel">
      <p className="pay-sim"><strong>{t("SIMULASI")}</strong> {t("Tidak ada uang yang berpindah. Ini hanya untuk demo.")}</p>
      {method === "QRIS_SIM" ? (
        <div className="pay-qr">
          <div className="qr-box">{src ? <SafeImage src={src} width={224} height={224} alt={t("Kode QR pembayaran simulasi untuk pesanan {id}", { id: orderId.slice(0, 8) })} /> : <span className="hint">{t("Membuat kode QR…")}</span>}</div>
          <div>
            <p style={{ margin: 0 }}>{t("Pindai dengan aplikasi pembayaran, lalu tekan tombol di bawah.")}</p>
            <p className="pay-amount">{idr(totalIdr)}</p>
          </div>
        </div>
      ) : (
        <div className="pay-qr">
          <div>
            <p style={{ margin: 0 }}>{t("Transfer ke rekening demo")}</p>
            <p className="pay-amount">Bank Demo 1234 5678 90</p>
            <p style={{ margin: 0 }}>{t("a.n. Beli-O (simulasi)")} · {idr(totalIdr)}</p>
          </div>
        </div>
      )}
    </div>
  );
}

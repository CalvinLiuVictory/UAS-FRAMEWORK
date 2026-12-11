"use client";
import { SafeImage } from "./safe-image";
import { Stars } from "./stars";
import Link from "next/link";
import { type ReactNode, useEffect, useRef, useState } from "react";
import { type ApiError, idr } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

export interface ProductView { id: string; title: string; priceIdr: number; stock: number; imageUrl?: string; promoted?: boolean; verified?: boolean; description?: string; rating?: { avg: number; count: number } }

export function ProductCard({ p }: { p: ProductView }) {
  const t = useT();
  return (
    <article className="pcard">
      <div className="img" style={{ ["--h" as string]: [...p.title].reduce((a, c) => a + c.charCodeAt(0), 0) % 360 }}>
        {p.imageUrl ? <SafeImage src={p.imageUrl} alt="" /> : <span aria-hidden="true">{p.title.slice(0, 1).toUpperCase()}</span>}
      </div>
      <div className="body">
        <div className="badges">
          {p.promoted && <span className="badge promo">{t("Promosi")}</span>}
          {p.verified && <span className="badge verified">✓ {t("Terverifikasi")}</span>}
        </div>
        <h3><Link href={`/products/${p.id}`}>{p.title}</Link></h3>
        <span className="price">{idr(p.priceIdr)}</span>
        {p.rating && <Stars value={p.rating.avg} count={p.rating.count} size={14} />}
        {p.stock <= 0 && <span className="badge bad">{t("Stok habis")}</span>}
      </div>
    </article>
  );
}

export function Skeleton({ rows = 3, h = 72 }: { rows?: number; h?: number }) {
  const t = useT();
  return (
    <div role="status" aria-live="polite" aria-label={t("Memuat")}>
      {Array.from({ length: rows }, (_, i) => <div key={i} className="skeleton" style={{ height: h, marginBottom: 12 }} />)}
      <span className="sr-only">{t("Memuat…")}</span>
    </div>
  );
}

export function EmptyState({ title, children }: { title: string; children?: ReactNode }) {
  return <div className="state"><h3>{title}</h3>{children}</div>;
}

export function ErrorState({ error, onRetry }: { error: ApiError; onRetry?: () => void }) {
  const t = useT();
  return (
    <div className="state error" role="alert">
      <h3>{t("Gagal memuat")}</h3>
      <p>{t(error.message)}</p>
      {onRetry && <button className="btn secondary" onClick={onRetry}>{t("Coba lagi")}</button>}
    </div>
  );
}

/** Tiga keadaan data: loading, error, dan (opsional) kosong. */
export function Async<T>({ s, empty, skeleton, children }: {
  s: { data?: T; error?: ApiError; loading: boolean; reload: () => void };
  empty?: (d: T) => ReactNode | null;
  skeleton?: ReactNode;
  children: (d: T) => ReactNode;
}) {
  if (s.loading && !s.data) return <>{skeleton ?? <Skeleton />}</>;
  if (s.error) return <ErrorState error={s.error} onRetry={s.reload} />;
  if (s.data === undefined) return null;
  const e = empty?.(s.data);
  return <>{e ?? children(s.data)}</>;
}

export function Field({ id, label, error, hint, children }: { id: string; label: string; error?: string; hint?: string; children: ReactNode }) {
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      {children}
      {hint && <span className="hint" id={`${id}-hint`}>{hint}</span>}
      {error && <span className="err" id={`${id}-err`}>{error}</span>}
    </div>
  );
}
export const describe = (id: string, error?: string, hint?: string) =>
  ({ "aria-describedby": [error && `${id}-err`, hint && `${id}-hint`].filter(Boolean).join(" ") || undefined, "aria-invalid": error ? true : undefined });

export function useToast() {
  const tr = useT();
  const [m, set] = useState<{ msg: string; bad?: boolean } | null>(null);
  useEffect(() => { if (!m) return; const h = setTimeout(() => set(null), 4000); return () => clearTimeout(h); }, [m]);
  const node = m ? <div className={`toast${m.bad ? " bad" : ""}`} role={m.bad ? "alert" : "status"}>{tr(m.msg)}</div> : null;
  return { show: (msg: string, bad = false) => set({ msg, bad }), node };
}

export function Confirm({ open, title, children, confirmLabel, danger, onConfirm, onCancel }: {
  open: boolean; title: string; children: ReactNode; confirmLabel: string; danger?: boolean; onConfirm: () => void; onCancel: () => void;
}) {
  const t = useT();
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const d = ref.current;
    if (!d) return;
    if (open && !d.open) d.showModal();
    if (!open && d.open) d.close();
  }, [open]);
  return (
    <dialog ref={ref} onClose={onCancel} aria-labelledby="dlg-title">
      <h2 id="dlg-title">{title}</h2>
      {children}
      <div className="row" style={{ justifyContent: "flex-end", marginTop: 16 }}>
        <button className="btn secondary" onClick={onCancel}>{t("Batal")}</button>
        <button className={`btn${danger ? " danger" : ""}`} onClick={onConfirm}>{confirmLabel}</button>
      </div>
    </dialog>
  );
}

"use client";
import { useId, useState } from "react";
import { useT } from "@/lib/i18n";

const STAR = "M12 2.5l2.9 6.2 6.6.8-4.9 4.6 1.3 6.6L12 17.4 6.1 20.7l1.3-6.6L2.5 9.5l6.6-.8z";
function Star({ on }: { on: boolean }) {
  return <svg viewBox="0 0 24 24" width="28" height="28" aria-hidden="true" className={`star${on ? " on" : ""}`}><path d={STAR} /></svg>;
}

/** Tampilan rating (hanya baca). */
export function Stars({ value, count, size = 16 }: { value: number; count?: number; size?: number }) {
  const t = useT();
  const full = Math.round(value);
  return (
    <span className="stars-ro" role="img" aria-label={count === 0 ? t("Belum ada rating") : t("Rating {v} dari 5", { v: value }) + (count !== undefined ? ", " + t("{n} ulasan", { n: count }) : "")}>
      {[1, 2, 3, 4, 5].map((n) => (
        <svg key={n} viewBox="0 0 24 24" width={size} height={size} className={`star${n <= full && count !== 0 ? " on" : ""}`} aria-hidden="true"><path d={STAR} /></svg>
      ))}
      {count !== undefined && <span className="stars-n">{count === 0 ? t("Belum ada ulasan") : `${value.toFixed(1)} (${count})`}</span>}
    </span>
  );
}

/** Pilihan rating dengan bintang yang bisa diklik. Berupa radio, jadi bisa dioperasikan dengan keyboard (panah). */
export function StarInput({ value, onChange, label }: { value: number; onChange: (n: number) => void; label?: string }) {
  const t = useT();
  const name = useId();
  const [hover, setHover] = useState(0);
  const shown = hover || value;
  return (
    <fieldset className="star-input" onMouseLeave={() => setHover(0)}>
      <legend className="legend">{label ?? t("Penilaian")}</legend>
      <div className="star-row">
        {[1, 2, 3, 4, 5].map((n) => (
          <label key={n} onMouseEnter={() => setHover(n)} title={t("{n} bintang", { n })}>
            <input type="radio" name={name} value={n} checked={value === n} onChange={() => onChange(n)} className="sr-only" />
            <span className="sr-only">{t("{n} bintang", { n })}</span>
            <Star on={n <= shown} />
          </label>
        ))}
        <span className="star-text" aria-hidden="true">{t(shown ? ["", "Buruk", "Kurang", "Cukup", "Bagus", "Sangat bagus"][shown]! : "Pilih bintang")}</span>
      </div>
    </fieldset>
  );
}

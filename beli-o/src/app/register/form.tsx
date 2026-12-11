"use client";
import Link from "next/link";
import { useState } from "react";
import { describe, Field } from "@/components/ui";
import { api, ApiError } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

export function RegisterForm() {
  const t = useT();
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string>();
  const [sent, setSent] = useState<string>();
  const [busy, setBusy] = useState(false);
  async function submit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    const email = String(f.get("email"));
    setBusy(true); setErrors({}); setFormError(undefined);
    try {
      await api("/api/auth/register", { method: "POST", body: { name: f.get("name"), email, password: f.get("password"), role: f.get("role") } });
      setSent(email);
    } catch (err) {
      if (err instanceof ApiError && err.code === "VALIDATION_FAILED") {
        const m: Record<string, string> = {};
        for (const d of err.details) m[d.path] = d.path === "password" ? t("Password minimal 8 karakter.") : d.path === "email" ? t("Format email tidak valid.") : t("Wajib diisi.");
        setErrors(m);
      } else setFormError(err instanceof ApiError ? (err.status === 409 ? t("Email ini sudah terdaftar.") : t(err.message)) : t("Terjadi kesalahan."));
    } finally { setBusy(false); }
  }
  if (sent) {
    return (
      <div className="card narrow" role="status">
        <h1>{t("Cek email Anda")}</h1>
        <p>{t("Kami mengirim tautan verifikasi ke")} <strong>{sent}</strong>. {t("Buka tautan itu untuk mengaktifkan akun.")}</p>
        <p className="hint">{t("Email kampus otomatis memasukkan Anda ke komunitas kampus. Email lain tetap bisa berbelanja tanpa komunitas.")}</p>
        <Link className="btn secondary" href="/login">{t("Ke halaman masuk")}</Link>
      </div>
    );
  }
  return (
    <div className="card narrow">
      <h1>{t("Daftar")}</h1>
      {formError && <div className="banner bad" role="alert">{formError}</div>}
      <form onSubmit={submit}>
        <Field id="name" label={t("Nama")} error={errors.name}><input id="name" name="name" autoComplete="name" required {...describe("name", errors.name)} /></Field>
        <Field id="email" label={t("Email")} error={errors.email} hint={t("Gunakan email kampus agar masuk ke komunitas.")}>
          <input id="email" name="email" type="email" autoComplete="email" required {...describe("email", errors.email, "x")} />
        </Field>
        <Field id="password" label={t("Password")} error={errors.password} hint={t("Minimal 8 karakter.")}>
          <input id="password" name="password" type="password" autoComplete="new-password" required minLength={8} {...describe("password", errors.password, "x")} />
        </Field>
        <fieldset>
          <legend className="legend">{t("Saya ingin")}</legend>
          <div className="choice"><input id="r-b" type="radio" name="role" value="BUYER" defaultChecked /><label htmlFor="r-b">{t("Membeli")}</label></div>
          <div className="choice"><input id="r-s" type="radio" name="role" value="SELLER" /><label htmlFor="r-s">{t("Berjualan")}</label></div>
        </fieldset>
        <button className="btn" disabled={busy} style={{ width: "100%" }}>{busy ? t("Memproses…") : t("Daftar")}</button>
      </form>
      <p style={{ marginTop: 16 }}>{t("Sudah punya akun?")} <Link href="/login">{t("Masuk")}</Link></p>
    </div>
  );
}

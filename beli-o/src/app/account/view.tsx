"use client";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Field, useToast } from "@/components/ui";
import { api, ApiError, useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

export function AccountView({ email, role }: { email: string; role: string }) {
  const t = useT();
  const router = useRouter();
  const acc = useApi<{ name: string }>("/api/account");
  const toast = useToast();
  const [name, setName] = useState<string>();
  const [cur, setCur] = useState(""); const [nw, setNw] = useState(""); const [pwErr, setPwErr] = useState<string>();
  const shown = name ?? acc.data?.name ?? "";
  async function saveName(e: React.FormEvent) {
    e.preventDefault();
    try { await api("/api/account", { method: "PATCH", body: { name: shown } }); toast.show(t("Profil disimpan")); router.refresh(); }
    catch (er) { toast.show(t(er instanceof ApiError ? er.message : "Gagal"), true); }
  }
  async function savePw(e: React.FormEvent) {
    e.preventDefault();
    if (nw.length < 8) return setPwErr(t("Password baru minimal 8 karakter."));
    try { await api("/api/account/password", { method: "POST", body: { currentPassword: cur, newPassword: nw } }); setPwErr(undefined); setCur(""); setNw(""); toast.show(t("Password diubah")); }
    catch (er) { setPwErr(t(er instanceof ApiError ? (er.status === 401 ? "Password saat ini salah." : er.message) : "Gagal")); }
  }
  return (
    <div className="narrow" style={{ maxWidth: 560 }}>
      <h1>{t("Akun saya")}</h1>
      <form className="card" onSubmit={saveName} aria-labelledby="h-prof">
        <h2 id="h-prof" style={{ fontSize: 20 }}>{t("Edit profil")}</h2>
        <Field id="nm" label={t("Nama")}><input id="nm" value={shown} onChange={(e) => setName(e.target.value)} maxLength={80} /></Field>
        <p className="hint">{t("Email: {email} · Peran: {role}", { email, role: t(role === "BUYER" ? "Pembeli" : role === "SELLER" ? "Penjual" : "Admin") })}</p>
        <button className="btn">{t("Simpan")}</button>
      </form>
      <form className="card" id="password" onSubmit={savePw} aria-labelledby="h-pw">
        <h2 id="h-pw" style={{ fontSize: 20 }}>{t("Ubah password")}</h2>
        <Field id="cur" label={t("Password saat ini")}><input id="cur" type="password" autoComplete="current-password" value={cur} onChange={(e) => setCur(e.target.value)} /></Field>
        <Field id="new" label={t("Password baru")} error={pwErr} hint={t("Minimal 8 karakter.")}><input id="new" type="password" autoComplete="new-password" value={nw} onChange={(e) => setNw(e.target.value)} aria-describedby={pwErr ? "new-err" : "new-hint"} /></Field>
        <button className="btn">{t("Ubah password")}</button>
      </form>
      {toast.node}
    </div>
  );
}

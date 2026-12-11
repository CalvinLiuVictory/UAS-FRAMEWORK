"use client";
import { useRouter } from "next/navigation";
import { signOut } from "next-auth/react";
import { useState } from "react";
import { Async, Confirm, Field, Skeleton, useToast } from "@/components/ui";
import { api, ApiError, useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

interface Pref { personalizationEnabled: boolean; promoNotificationFrequency: "OFF" | "WEEKLY" | "EVERY_PROMO" }
interface Community { id: string; name: string; location: string }

export function SettingsView({ role }: { role: "BUYER" | "SELLER" }) {
  const t = useT();
  const router = useRouter();
  const pref = useApi<Pref>("/api/preferences/me");
  const comm = useApi<Community[]>("/api/communities/me");
  const toast = useToast();
  const [del, setDel] = useState(false);
  const [pw, setPw] = useState("");
  const [pwErr, setPwErr] = useState<string>();
  const patch = async (body: Partial<Pref>) => {
    try { await api("/api/preferences/me", { method: "PATCH", body }); pref.reload(); toast.show(t("Pengaturan disimpan")); } catch { toast.show(t("Gagal menyimpan"), true); }
  };
  async function remove() {
    try { await api("/api/account", { method: "DELETE", body: { password: pw } }); await signOut({ redirect: false }); router.push("/"); router.refresh(); }
    catch (e) { setPwErr(t(e instanceof ApiError ? (e.status === 409 ? "Masih ada pesanan aktif. Selesaikan atau batalkan dulu." : "Password salah.") : "Gagal menghapus akun")); }
  }
  return (
    <>
      <h1>{t("Pengaturan privasi")}</h1>
      {role === "BUYER" && (
        <section className="card" aria-labelledby="h-rec">
          <h2 id="h-rec">{t("Rekomendasi dan notifikasi")}</h2>
          <p className="muted">{t("Rekomendasi memakai riwayat belanja Anda dan hanya aktif jika Anda setuju. Anda bisa mematikannya kapan saja.")}</p>
          <Async s={pref} skeleton={<Skeleton rows={2} h={44} />}>
            {(p) => (
              <>
                <div className="choice"><input id="pers" type="checkbox" role="switch" checked={p.personalizationEnabled} onChange={(e) => patch({ personalizationEnabled: e.target.checked })} /><label htmlFor="pers">{t("Rekomendasi personal berdasarkan riwayat belanja")}</label></div>
                <Field id="freq" label={t("Notifikasi promo")}><select id="freq" value={p.promoNotificationFrequency} onChange={(e) => patch({ promoNotificationFrequency: e.target.value as Pref["promoNotificationFrequency"] })}>
                  <option value="OFF">{t("Mati")}</option><option value="WEEKLY">{t("Mingguan")}</option><option value="EVERY_PROMO">{t("Setiap ada promo")}</option></select></Field>
              </>
            )}
          </Async>
        </section>
      )}
      <section className="card" aria-labelledby="h-com">
        <h2 id="h-com">{t("Komunitas saya")}</h2>
        <p className="muted">{t("Komunitas ditentukan dari domain email kampus Anda. Hanya domainnya yang dipakai.")}</p>
        <Async s={comm} skeleton={<Skeleton rows={1} h={44} />} empty={(c) => (c.length === 0 ? <p>{t("Anda belum tergabung di komunitas mana pun.")}</p> : null)}>
          {(c) => <ul style={{ listStyle: "none", padding: 0 }}>{c.map((x) => (
            <li key={x.id} className="row between" style={{ padding: "8px 0" }}><span><span className="badge community">{t("Komunitas")}</span> {x.name} <span className="muted">({x.location})</span></span>
              <button className="btn small secondary" onClick={async () => { await api(`/api/communities/${x.id}/leave`, { method: "POST" }); comm.reload(); toast.show(t("Anda keluar dari komunitas")); }}>{t("Tinggalkan")}<span className="sr-only"> {t("dari {name}", { name: x.name })}</span></button></li>
          ))}</ul>}
        </Async>
      </section>
      <section className="card" aria-labelledby="h-del">
        <h2 id="h-del">{t("Hapus akun")}</h2>
        <p className="muted">{t("Data pribadi dan keranjang dihapus, riwayat pesanan dianonimkan. Tindakan ini tidak bisa dibatalkan.")}</p>
        <button className="btn danger" onClick={() => { setPw(""); setPwErr(undefined); setDel(true); }}>{t("Hapus akun saya")}</button>
      </section>
      <Confirm open={del} title={t("Hapus akun?")} confirmLabel={t("Hapus permanen")} danger onConfirm={remove} onCancel={() => setDel(false)}>
        <Field id="del-pw" label={t("Masukkan password untuk konfirmasi")} error={pwErr}><input id="del-pw" type="password" value={pw} onChange={(e) => setPw(e.target.value)} autoComplete="current-password" aria-describedby={pwErr ? "del-pw-err" : undefined} /></Field>
      </Confirm>
      {toast.node}
    </>
  );
}

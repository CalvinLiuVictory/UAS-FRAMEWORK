"use client";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { signOut } from "next-auth/react";
import { useEffect, useRef, useState } from "react";
import { useT } from "@/lib/i18n";
import { Icon } from "./icons";

export interface MenuUser { name: string; email: string; role: "BUYER" | "SELLER" | "ADMIN" }
const ROLE_LABEL = { BUYER: "Pembeli", SELLER: "Penjual", ADMIN: "Admin" } as const;
const initials = (n: string) => n.split(/\s+/).filter(Boolean).slice(0, 2).map((w) => w[0]!.toUpperCase()).join("") || "?";

export function UserMenu({ user }: { user: MenuUser }) {
  const t = useT();
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const wrap = useRef<HTMLDivElement>(null);
  const btn = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    if (!open) return;
    const down = (e: MouseEvent) => { if (!wrap.current?.contains(e.target as Node)) setOpen(false); };
    const key = (e: KeyboardEvent) => {
      if (e.key === "Escape") { setOpen(false); btn.current?.focus(); }
      if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        e.preventDefault();
        const items = [...(wrap.current?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? [])];
        const i = items.indexOf(document.activeElement as HTMLElement);
        items[(i + (e.key === "ArrowDown" ? 1 : -1) + items.length) % items.length]?.focus();
      }
    };
    document.addEventListener("mousedown", down); document.addEventListener("keydown", key);
    wrap.current?.querySelector<HTMLElement>('[role="menuitem"]')?.focus();
    return () => { document.removeEventListener("mousedown", down); document.removeEventListener("keydown", key); };
  }, [open]);
  const items: { href: string; label: string; icon: string }[] = [
    { href: "/account", label: "Edit akun", icon: "user" },
    { href: "/account#password", label: "Ubah password", icon: "key" },
    ...(user.role !== "ADMIN" ? [{ href: "/settings", label: "Preferensi dan privasi", icon: "settings" }] : []),
    ...(user.role === "BUYER" ? [{ href: "/orders", label: "Pesanan saya", icon: "receipt" }] : []),
    ...(user.role === "SELLER" ? [{ href: "/seller", label: "Dashboard penjual", icon: "shop" }] : []),
  ];
  return (
    <div className="menu-wrap" ref={wrap}>
      <button ref={btn} className="avatar-btn" aria-haspopup="menu" aria-expanded={open} onClick={() => setOpen(!open)}>
        <span className="avatar" aria-hidden="true">{initials(user.name)}</span>
        <span className="sr-only">{t("Menu akun")} {user.name}</span>
        <Icon name="chevron" size={16} />
      </button>
      {open && (
        <div className="menu" role="menu" aria-label={t("Menu akun")}>
          <div className="menu-head">
            <span className="avatar big" aria-hidden="true">{initials(user.name)}</span>
            <div><strong>{user.name}</strong><div className="hint">{user.email}</div><span className="role-pill">{t(ROLE_LABEL[user.role])}</span></div>
          </div>
          {items.map((i) => (
            <Link key={i.href} role="menuitem" href={i.href} className="menu-item" onClick={() => setOpen(false)}><Icon name={i.icon} size={18} />{t(i.label)}</Link>
          ))}
          <button role="menuitem" className="menu-item danger" onClick={async () => { await signOut({ redirect: false }); setOpen(false); router.push("/"); router.refresh(); }}>
            <Icon name="logout" size={18} />{t("Keluar")}
          </button>
        </div>
      )}
    </div>
  );
}

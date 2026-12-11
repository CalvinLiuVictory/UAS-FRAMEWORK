"use client";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { type Lang, useLang, useT } from "@/lib/i18n";
import { Icon } from "./icons";

const setCookie = (k: string, v: string) => { document.cookie = `${k}=${v}; path=/; max-age=31536000; samesite=lax`; };

export function LangSwitch() {
  const lang = useLang(); const router = useRouter(); const t = useT();
  const pick = (l: Lang) => { if (l === lang) return; setCookie("lang", l); document.documentElement.lang = l; router.refresh(); };
  return (
    <div className="seg" role="group" aria-label={t("Bahasa")}>
      {(["id", "en"] as const).map((l) => (
        <button key={l} type="button" aria-pressed={lang === l} lang={l} onClick={() => pick(l)} title={l === "id" ? "Bahasa Indonesia" : "English"}>{l.toUpperCase()}</button>
      ))}
    </div>
  );
}

export function ThemeToggle({ initial }: { initial: "light" | "dark" | null }) {
  const t = useT();
  const [theme, setTheme] = useState<"light" | "dark">(initial ?? "light");
  useEffect(() => {
    if (!initial) setTheme(matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
  }, [initial]);
  const flip = () => { const n = theme === "dark" ? "light" : "dark"; setTheme(n); setCookie("theme", n); document.documentElement.dataset.theme = n; };
  return (
    <button type="button" className="icon-btn" onClick={flip} aria-pressed={theme === "dark"} title={theme === "dark" ? t("Beralih ke tema terang") : t("Beralih ke tema gelap")}>
      <Icon name={theme === "dark" ? "sun" : "moon"} size={20} />
      <span className="sr-only">{t("Tema gelap")}</span>
    </button>
  );
}

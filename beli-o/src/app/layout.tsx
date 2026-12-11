import type { Metadata } from "next";
import Link from "next/link";
import type { ReactNode } from "react";
import { Nav, SearchBox } from "@/components/nav";
import localFont from "next/font/local";
import { getLang, getT, getTheme } from "@/lib/i18n-server";
import { LangProvider } from "@/lib/i18n";
import { getViewer } from "@/lib/viewer";
import "./globals.css";

export const metadata: Metadata = { title: { default: "Beli-O", template: "%s | Beli-O" }, description: "Marketplace komunitas kampus" };
export const dynamic = "force-dynamic";

const head = localFont({ src: "./fonts/bricolage-grotesque-latin-800-normal.woff2", weight: "800", variable: "--f-head", display: "swap" });
const body = localFont({
  src: [{ path: "./fonts/figtree-latin-400-normal.woff2", weight: "400" }, { path: "./fonts/figtree-latin-600-normal.woff2", weight: "600" }],
  variable: "--f-body", display: "swap",
});

export default async function RootLayout({ children }: { children: ReactNode }) {
  const viewer = await getViewer();
  const lang = await getLang(); const theme = await getTheme(); const t = await getT();
  return (
    <html lang={lang} data-theme={theme ?? undefined} className={`${head.variable} ${body.variable}`}>
      <head>
      </head>
      <body>
        <LangProvider lang={lang}>
        <a className="skip" href="#isi">{t("Lewati ke konten")}</a>
        <header className="site-header">
          <div className="bar">
            <Link className="logo" href={viewer?.role === "SELLER" ? "/seller" : viewer?.role === "ADMIN" ? "/admin" : "/"}>Beli-O</Link>
            {(!viewer || viewer.role === "BUYER") && <SearchBox />}
            <Nav theme={theme} user={viewer ? { name: viewer.name, email: viewer.email, role: viewer.role } : null} />
          </div>
        </header>
        <main id="isi">{children}</main>
        <footer className="site-footer">
          <div className="bar"><Link href="/settings">{t("Kebijakan privasi")}</Link><span>{t("Bantuan")}</span><span>{t("Beli-O, proyek kuliah")}</span></div>
        </footer>
        </LangProvider>
      </body>
    </html>
  );
}

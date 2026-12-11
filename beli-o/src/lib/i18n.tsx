"use client";
import { createContext, type ReactNode, useCallback, useContext } from "react";
import { type Lang, translate } from "./i18n-core";

export type { Lang };
const Ctx = createContext<Lang>("id");

export function LangProvider({ lang, children }: { lang: Lang; children: ReactNode }) {
  return <Ctx.Provider value={lang}>{children}</Ctx.Provider>;
}

export function useLang(): Lang { return useContext(Ctx); }
export function useT() {
  const lang = useContext(Ctx);
  return useCallback((id: string, vars?: Record<string, string | number>) => translate(lang, id, vars), [lang]);
}

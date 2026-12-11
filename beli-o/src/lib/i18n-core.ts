import { EN } from "./en";
import { KEY_PATTERN, KEYS } from "./keys";
export type Lang = "id" | "en";
/** Terjemahkan teks. Kunci = teks Indonesia (bahasa sumber) atau kunci stabil terdaftar di keys.ts (mis. "cart.clear"). Tanpa padanan, teks asli dipakai. Placeholder: {nama}. */
export function translate(lang: Lang, id: string, vars?: Record<string, string | number>): string {
  const k = KEY_PATTERN.test(id) ? KEYS[id] : undefined;
  const s = k ? k[lang] : lang === "en" ? (EN[id] ?? id) : id;
  return vars ? s.replace(/\{(\w+)\}/g, (_, k) => String(vars[k] ?? `{${k}}`)) : s;
}

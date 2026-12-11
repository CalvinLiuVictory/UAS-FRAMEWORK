import { readdirSync, readFileSync, statSync } from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";
import { EN } from "./en";
import { KEY_PATTERN, KEYS } from "./keys";
import { calvin } from "./en/calvin";
import { common } from "./en/common";
import { daud } from "./en/daud";
import { edgard } from "./en/edgard";
import { wenzel } from "./en/wenzel";
import { yeri } from "./en/yeri";

function walk(dir: string, out: string[] = []): string[] {
  for (const f of readdirSync(dir)) {
    const p = path.join(dir, f);
    if (statSync(p).isDirectory()) { if (f !== "en" && f !== "generated") walk(p, out); }
    else if (/\.tsx?$/.test(f) && !/\.test\.ts$/.test(f) && f !== "en.ts") out.push(p);
  }
  return out;
}

describe("i18n: kunci berupa teks Indonesia", () => {
  it("setiap t(\"...\") di kode punya padanan Inggris (cegah teks diubah lalu terjemahan diam-diam hilang)", () => {
    const keys = new Set<string>();
    for (const f of walk(path.resolve(__dirname, ".."))) {
      for (const m of readFileSync(f, "utf8").matchAll(/\bt\(\s*"((?:[^"\\]|\\.)+)"/g)) keys.add(m[1].replace(/\\"/g, '"'));
    }
    const missing = [...keys].filter((k) => !(k in EN) && !(KEY_PATTERN.test(k) && k in KEYS));
    expect(missing).toEqual([]);
  });
  it("tidak ada kunci ganda dengan terjemahan berbeda antar kamus anggota", () => {
    const seen = new Map<string, string>();
    const clash: string[] = [];
    for (const d of [common, daud, yeri, wenzel, edgard, calvin] as Record<string, string>[]) {
      for (const [k, v] of Object.entries(d)) { if (seen.has(k) && seen.get(k) !== v) clash.push(k); seen.set(k, v); }
    }
    expect(clash).toEqual([]);
  });
  it("kunci stabil: format benar, id/en terisi, placeholder sama, dan tidak bentrok dengan teks Indonesia", () => {
    const slots = (x: string) => (x.match(/\{\w+\}/g) ?? []).sort().join(",");
    const bad = Object.entries(KEYS).filter(([k, v]) => !KEY_PATTERN.test(k) || !v.id.trim() || !v.en.trim() || slots(v.id) !== slots(v.en) || k in EN).map(([k]) => k);
    expect(bad).toEqual([]);
  });
  it("kunci stabil yang terdaftar dipakai di kode (tidak ada kunci yatim)", () => {
    const src = walk(path.resolve(__dirname, "..")).map((f) => readFileSync(f, "utf8")).join("\n");
    const unused = Object.keys(KEYS).filter((k) => !src.includes(`t("${k}"`));
    expect(unused).toEqual([]);
  });
});

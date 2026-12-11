import { FlatCompat } from "@eslint/eslintrc";
import path from "node:path";
import { fileURLToPath } from "node:url";

const compat = new FlatCompat({ baseDirectory: path.dirname(fileURLToPath(import.meta.url)) });
const concepts = ["authentication","product","cart","order","review","promotion","preference","seller-verification","community"];

// Aturan C1: satu concept tidak boleh mengimpor concept lain.
const conceptRules = concepts.map((name) => ({
  files: [`src/concepts/${name}/**/*.{ts,tsx}`],
  rules: {
    "no-restricted-imports": ["error", {
      patterns: [{
        group: concepts.filter((c) => c !== name).flatMap((c) => [`@/concepts/${c}`, `@/concepts/${c}/*`, `**/concepts/${c}`, `**/concepts/${c}/*`, `../${c}`, `../${c}/*`]).concat(["@/syncs/*", "@/syncs"]),
        message: "Concept tidak boleh mengimpor concept lain atau sync. Hubungkan lewat sync (B5).",
      }],
    }],
  },
}));

// Usulan arsitektur: lapisan UI tidak menyentuh Prisma atau concept langsung.
const uiRule = {
  files: ["src/components/**/*.{ts,tsx}"],
  rules: {
    "no-restricted-imports": ["error", {
      patterns: [{ group: ["@prisma/client", "@/concepts/*", "@/lib/db", "@/persistence/*"], message: "Komponen UI tidak boleh mengakses Prisma atau concept langsung." }],
    }],
  },
};

const config = [
  { ignores: ["src/generated/**", "next-env.d.ts", ".next/**", "node_modules/**", "coverage/**", "playwright-report/**"] },
  ...compat.extends("next/core-web-vitals", "next/typescript"),
  ...conceptRules,
  uiRule,
];

export default config;

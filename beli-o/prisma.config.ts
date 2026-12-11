import "dotenv/config";
import { defineConfig } from "prisma/config";

// CLI (migrate, db push) memakai DIRECT_URL bila ada. Neon dan Supabase menyediakan URL langsung (tanpa pooler)
// yang diperlukan untuk migrasi. Aplikasi saat berjalan memakai DATABASE_URL (boleh lewat pooler).
export default defineConfig({
  schema: "prisma/schema.prisma",
  migrations: { path: "prisma/migrations", seed: "tsx prisma/seed.ts" },
  datasource: {
    url: process.env.DIRECT_URL ?? process.env.DATABASE_URL ?? "postgresql://u:p@localhost:5432/db",
    ...(process.env.SHADOW_DATABASE_URL ? { shadowDatabaseUrl: process.env.SHADOW_DATABASE_URL } : {}),
  },
});

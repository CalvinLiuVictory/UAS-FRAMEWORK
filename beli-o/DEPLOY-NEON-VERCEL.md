# Deploy cepat: Neon + Vercel

Prasyarat: akun Neon, akun Vercel, Node 22, `npm i -g neonctl vercel`.

## 1. Database Neon (region Singapore)
```bash
neonctl auth
neonctl projects create --name beli-o --region-id aws-ap-southeast-1
neonctl connection-string --pooled   # -> DATABASE_URL
neonctl connection-string            # -> DIRECT_URL (tanpa -pooler)
```

## 2. Migrasi + data awal (dari komputer Anda)
```bash
npm ci
export DIRECT_URL="<url direct>"  DATABASE_URL="<url direct>"
npx prisma migrate deploy
SEED_ADMIN_PASSWORD="<kuat>" SEED_DEMO_PASSWORD="<kuat>" npm run db:seed
```

## 3. Vercel
```bash
vercel link
for v in DATABASE_URL DIRECT_URL AUTH_SECRET AUTH_TRUST_HOST APP_URL CRON_SECRET; do vercel env add $v production; done
# AUTH_SECRET & CRON_SECRET: openssl rand -base64 32 ; AUTH_TRUST_HOST=true
# Opsional demo tanpa email: AUTO_VERIFY=true ; unggah gambar: BLOB_READ_WRITE_TOKEN
vercel --prod
```
Cek: `https://<proyek>.vercel.app/api/health` -> `{"status":"ok"}`.

---
# Alternatif: Railway (database tetap Neon)

1. Push folder ini ke repo GitHub. `Dockerfile` dan `railway.json` sudah siap; saat start, kontainer menjalankan `prisma migrate deploy` lalu `npm start`.
2. Railway -> New Project -> Deploy from GitHub repo.
3. Service -> Variables -> Raw Editor -> tempel isi `railway-variables.env`, ganti `APP_URL` dengan domain Railway Anda setelah *Generate Domain*.
4. Data awal (sekali), dari komputer Anda: `SEED_ADMIN_PASSWORD=... SEED_DEMO_PASSWORD=... DIRECT_URL=<direct> DATABASE_URL=<direct> npm run db:seed`.
5. Cek `https://<domain>/api/health`.
Catatan: cron `/api/cron/expire-promotions` di `vercel.json` tidak jalan di Railway; buat Cron Job Railway yang memanggilnya dengan `Authorization: Bearer $CRON_SECRET`.

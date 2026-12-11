import "dotenv/config";
import { readFile } from "node:fs/promises";
import { extname, join, resolve, sep } from "node:path";
import { makeClient } from "../src/lib/db";
import { putBlob } from "../src/lib/blob";

/**
 * Memindahkan gambar produk dari path relatif (mis. "/produk/kopi.jpg") ke Vercel Blob,
 * lalu mengganti Product.imageUrl di basis data dengan URL Blob.
 *
 *   npx tsx scripts/images-to-blob.ts                 # simulasi, tidak mengubah apa pun
 *   npx tsx scripts/images-to-blob.ts --apply         # unggah dan perbarui basis data
 *   npx tsx scripts/images-to-blob.ts --dir=../foto   # folder asal gambar (bawaan: ./public)
 *
 * Butuh DATABASE_URL (Neon) dan BLOB_READ_WRITE_TOKEN di .env.
 * Aman diulang: produk yang imageUrl-nya sudah berupa http(s) dilewati.
 */
const TYPES: Record<string, string> = {
  ".jpg": "image/jpeg",
  ".jpeg": "image/jpeg",
  ".png": "image/png",
  ".webp": "image/webp",
  ".svg": "image/svg+xml",
};

async function main() {
  const apply = process.argv.includes("--apply");
  const dirArg = process.argv.find((a) => a.startsWith("--dir="))?.slice(6);
  const root = resolve(dirArg ?? "public");
  if (apply && !process.env.BLOB_READ_WRITE_TOKEN)
    throw new Error("BLOB_READ_WRITE_TOKEN belum diisi di .env");

  const db = makeClient();
  const rows = await db.product.findMany({
    where: { imageUrl: { startsWith: "/" } },
    select: { id: true, title: true, sellerId: true, imageUrl: true },
  });
  console.log(
    `${rows.length} produk memakai path relatif. Folder asal: ${root}. Mode: ${apply ? "TERAPKAN" : "simulasi"}`,
  );

  let ok = 0,
    missing = 0,
    failed = 0;
  for (const p of rows) {
    if (p.imageUrl === null) {
      console.log(`LEWATI  ${p.title}: imageUrl kosong`);
      failed++;
      continue;
    }

    const imageUrl = p.imageUrl;
    const file = resolve(join(root, imageUrl));
    const type = TYPES[extname(imageUrl).toLowerCase()];
    if (!file.startsWith(root + sep) || !type) {
      console.log(
        `LEWATI  ${p.title}: ${imageUrl} (path/format tidak didukung)`,
      );
      failed++;
      continue;
    }
    let buf: Buffer;
    try {
      buf = await readFile(file);
    } catch {
      console.log(`HILANG  ${p.title}: ${file}`);
      missing++;
      continue;
    }
    if (!apply) {
      console.log(
        `SIAP    ${p.title}: ${imageUrl} (${Math.round(buf.length / 1024)} KB)`,
      );
      ok++;
      continue;
    }
    try {
      const { url } = await putBlob(
        `products/${p.sellerId}/img${extname(imageUrl).toLowerCase()}`,
        new Blob([new Uint8Array(buf)], { type }),
        type,
      );
      await db.product.update({ where: { id: p.id }, data: { imageUrl: url } });
      console.log(`OK      ${p.title}: ${url}`);
      ok++;
    } catch (e) {
      console.log(`GAGAL   ${p.title}: ${(e as Error).message}`);
      failed++;
    }
  }
  console.log(
    `Selesai. berhasil/siap: ${ok}, berkas hilang: ${missing}, gagal/dilewati: ${failed}`,
  );
  await db.$disconnect();
}
main().catch((e) => {
  console.error(e);
  process.exit(1);
});

const TYPES: Record<string, string> = { "image/jpeg": "jpg", "image/png": "png", "image/webp": "webp" };
export const MAX_IMAGE_BYTES = 4 * 1024 * 1024; // batas body fungsi Vercel ±4,5 MB

export type ImageCheck = { file: File; ext: string } | { error: string; status: 400 | 413 | 415 };

/** Validasi unggahan gambar di batas kepercayaan: tipe, ukuran, dan tanda tangan isi berkas. */
export async function checkImage(file: unknown): Promise<ImageCheck> {
  if (!(file instanceof File)) return { error: "Berkas tidak ditemukan", status: 400 };
  const ext = TYPES[file.type];
  if (!ext) return { error: "Format harus JPG, PNG, atau WebP", status: 415 };
  if (file.size > MAX_IMAGE_BYTES) return { error: "Ukuran maksimal 4 MB", status: 413 };

  // Jangan percaya file.type dari klien: cek tanda tangan (magic bytes) isi berkas.
  const h = new Uint8Array(await file.slice(0, 12).arrayBuffer());
  const isJpg = h[0] === 0xff && h[1] === 0xd8 && h[2] === 0xff;
  const isPng = h[0] === 0x89 && h[1] === 0x50 && h[2] === 0x4e && h[3] === 0x47;
  const isWebp = h[0] === 0x52 && h[1] === 0x49 && h[2] === 0x46 && h[3] === 0x46 && h[8] === 0x57 && h[9] === 0x45 && h[10] === 0x42 && h[11] === 0x50;
  const okSig = ext === "jpg" ? isJpg : ext === "png" ? isPng : isWebp;
  if (!okSig) return { error: "Isi berkas bukan gambar yang valid", status: 415 };
  return { file, ext };
}

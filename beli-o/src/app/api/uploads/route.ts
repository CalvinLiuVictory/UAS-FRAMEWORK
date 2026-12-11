import { NextResponse } from "next/server";
import { getViewer } from "@/lib/viewer";
import { putBlob } from "@/lib/blob";
import { checkImage } from "@/lib/image-check";
import { allow, clientIp } from "@/lib/rate-limit";

export const runtime = "nodejs";

/** POST multipart/form-data dengan field `file`. Hanya penjual dan admin. */
export async function POST(req: Request) {
  const v = await getViewer();
  if (!v) return NextResponse.json({ error: "Belum login" }, { status: 401 });
  if (v.role !== "SELLER" && v.role !== "ADMIN") return NextResponse.json({ error: "Tidak diizinkan" }, { status: 403 });

  if (!allow(`upload:${v.id}:${clientIp(req)}`, 20, 60_000)) return NextResponse.json({ error: "Terlalu banyak unggahan, coba lagi sebentar lagi" }, { status: 429 });

  const form = await req.formData().catch(() => null);
  const img = await checkImage(form?.get("file"));
  if ("error" in img) return NextResponse.json({ error: img.error }, { status: img.status });
  const { file, ext } = img;

  try {
    const { url } = await putBlob(`products/${v.id}/img.${ext}`, file, file.type);
    return NextResponse.json({ url }, { status: 201 });
  } catch (e) {
    console.error("[upload] gagal:", e);
    const notConfigured = e instanceof Error && e.message === "BLOB_NOT_CONFIGURED";
    return NextResponse.json({ error: notConfigured ? "Penyimpanan gambar belum dikonfigurasi" : "Gagal mengunggah gambar" }, { status: 500 });
  }
}

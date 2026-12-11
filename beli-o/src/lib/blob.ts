/**
 * Unggah ke Vercel Blob lewat REST API (tanpa paket tambahan).
 * Butuh BLOB_READ_WRITE_TOKEN (Vercel → Storage → Blob → Connect Project).
 */
export interface BlobResult { url: string; pathname: string }

export async function putBlob(pathname: string, body: Blob, contentType: string): Promise<BlobResult> {
  const token = process.env.BLOB_READ_WRITE_TOKEN;
  if (!token) throw new Error("BLOB_NOT_CONFIGURED");
  const res = await fetch(`https://blob.vercel-storage.com/${encodeURIComponent(pathname).replace(/%2F/g, "/")}`, {
    method: "PUT",
    headers: {
      authorization: `Bearer ${token}`,
      "x-api-version": "7",
      "x-content-type": contentType,
      "x-add-random-suffix": "1",
      "x-cache-control-max-age": "31536000",
    },
    body,
  });
  if (!res.ok) {
    const detail = await res.text().catch(() => "");
    console.error(`[upload] Vercel Blob menolak: status ${res.status} ${detail.slice(0, 300)}`);
    throw new Error(`BLOB_UPLOAD_FAILED_${res.status}`);
  }
  const j = (await res.json()) as BlobResult;
  return { url: j.url, pathname: j.pathname };
}

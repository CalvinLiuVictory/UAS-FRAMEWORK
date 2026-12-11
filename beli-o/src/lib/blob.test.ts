import { describe, expect, it } from "vitest";
import { putBlob } from "./blob";

const rej = (p: Promise<unknown>, msg: string) => expect(p).rejects.toMatchObject({ message: msg });

async function withEnv<T>(token: string | undefined, fakeFetch: typeof fetch | undefined, fn: () => Promise<T>) {
  const oldToken = process.env.BLOB_READ_WRITE_TOKEN;
  const oldFetch = globalThis.fetch;
  const oldErr = console.error;
  if (token === undefined) delete process.env.BLOB_READ_WRITE_TOKEN; else process.env.BLOB_READ_WRITE_TOKEN = token;
  if (fakeFetch) globalThis.fetch = fakeFetch;
  console.error = () => undefined;
  try { return await fn(); } finally {
    if (oldToken === undefined) delete process.env.BLOB_READ_WRITE_TOKEN; else process.env.BLOB_READ_WRITE_TOKEN = oldToken;
    globalThis.fetch = oldFetch;
    console.error = oldErr;
  }
}

describe("putBlob (unggah gambar ke Vercel Blob)", () => {
  it("putBlob/requires_token_configured", async () => {
    await withEnv(undefined, undefined, () => rej(putBlob("products/u/img.png", new Blob(["x"]), "image/png"), "BLOB_NOT_CONFIGURED"));
  });
  it("putBlob/effects_sends_token_and_returns_url", async () => {
    let seen: { url: string; headers: Record<string, string> } | undefined;
    const fake = (async (url: string, init: RequestInit) => {
      seen = { url, headers: init.headers as Record<string, string> };
      return new Response(JSON.stringify({ url: "https://x.public.blob.vercel-storage.com/products/u/img-abc.png", pathname: "products/u/img-abc.png" }), { status: 200 });
    }) as unknown as typeof fetch;
    const r = await withEnv("tok", fake, () => putBlob("products/u/img.png", new Blob(["x"]), "image/png"));
    expect(r.url).toBe("https://x.public.blob.vercel-storage.com/products/u/img-abc.png");
    expect(seen?.url).toBe("https://blob.vercel-storage.com/products/u/img.png");
    expect(seen?.headers.authorization).toBe("Bearer tok");
    expect(seen?.headers["x-content-type"]).toBe("image/png");
  });
  it("putBlob/requires_storage_accepts_upload", async () => {
    const fake = (async () => new Response('{"error":{"code":"bad_request"}}', { status: 400 })) as unknown as typeof fetch;
    await withEnv("tok", fake, () => rej(putBlob("products/u/img.png", new Blob(["x"]), "image/png"), "BLOB_UPLOAD_FAILED_400"));
  });
});

/** Pembatas laju sederhana dalam memori (per instance). Cukup untuk demo; untuk produksi multi-instance pakai Redis/Upstash. */
const hits = new Map<string, { n: number; reset: number }>();

/** Mengembalikan true bila permintaan masih diizinkan. */
export function allow(key: string, limit: number, windowMs: number, now = Date.now()): boolean {
  if (hits.size > 5000) for (const [k, v] of hits) if (v.reset < now) hits.delete(k);
  const h = hits.get(key);
  if (!h || h.reset < now) { hits.set(key, { n: 1, reset: now + windowMs }); return true; }
  return ++h.n <= limit;
}
export function resetRateLimits() { hits.clear(); }
export function clientIp(req: Request): string {
  return req.headers.get("x-forwarded-for")?.split(",")[0]?.trim() ?? "local";
}

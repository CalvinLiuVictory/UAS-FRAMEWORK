import { type ZodType, ZodError } from "zod";
import { ConceptError, HTTP_STATUS } from "@/lib/errors";
import { allow, clientIp, resetRateLimits as resetHits } from "@/lib/rate-limit";
import type { createApp } from "@/syncs/app";

export type App = ReturnType<typeof createApp>;
export type Role = "BUYER" | "SELLER" | "ADMIN";

/** Hal yang berbeda antara produksi (Prisma + Auth.js) dan tes (memori). */
export interface Runtime {
  app(): App;
  /** Menjalankan fn dalam satu transaksi (S11 sampai S13 harus atomik). */
  atomic<T>(fn: (app: App) => Promise<T>): Promise<T>;
  session(req: Request): Promise<string | undefined>;
  sendVerificationEmail(email: string, token: string): Promise<void>;
  cronSecret?: string;
}

export interface Ctx<B, Q> {
  app: App;
  rt: Runtime;
  req: Request;
  session: string;
  user: string;
  role?: Role;
  body: B;
  query: Q;
  params: Record<string, string>;
}
export interface Result {
  status: number;
  data?: unknown;
  /** Isi mentah (mis. gambar); bila ada, dikirim apa adanya tanpa amplop JSON. */
  raw?: Uint8Array<ArrayBuffer>;
  headers?: Record<string, string>;
}

export interface RouteDef<B = unknown, Q = unknown> {
  /** Peran yang boleh. Kosong berarti publik. Sesi opsional bila `optionalSession`. */
  roles?: Role[];
  anyRole?: boolean;
  optionalSession?: boolean;
  body?: ZodType<B, unknown>;
  query?: ZodType<Q, unknown>;
  rateLimit?: { limit: number; windowMs: number };
  run(ctx: Ctx<B, Q>): Promise<Result>;
}
/** Tipe B dan Q disimpulkan dari skema Zod di dalam definisi; hasilnya diseragamkan agar bisa disimpan dalam satu peta. */
export const defineRoute = <B = undefined, Q = undefined>(d: RouteDef<B, Q>) =>
  d as unknown as RouteDef<never, never>;

export const resetRateLimits = resetHits;

function errorResponse(
  status: number,
  code: string,
  message: string,
  details?: unknown,
) {
  return Response.json(
    { error: { code, message, ...(details ? { details } : {}) } },
    { status },
  );
}

const CODE_NAME: Record<string, string> = { INVALID: "VALIDATION_FAILED" };

export async function handle(
  rt: Runtime,
  def: RouteDef<never, never>,
  req: Request,
  params: Record<string, string> = {},
): Promise<Response> {
  try {
    if (def.rateLimit && !allow(`${new URL(req.url).pathname}:${clientIp(req)}`, def.rateLimit.limit, def.rateLimit.windowMs))
      return errorResponse(429, "RATE_LIMITED", "Terlalu banyak permintaan");

    const app = rt.app();
    let session = "";
    let user = "";
    let role: Role | undefined;
    if (def.roles || def.anyRole || def.optionalSession) {
      const s = await rt.session(req);
      if (s) {
        try {
          user = await app.concepts.authentication.getUser(s);
          role = await app.concepts.authentication.getRole(user);
          session = s;
        } catch (e) {
          if (!def.optionalSession) throw e;
        }
      }
      if (!def.optionalSession && !session)
        throw new ConceptError("UNAUTHENTICATED", "Belum login");
      if (def.roles && !def.anyRole && role && !def.roles.includes(role))
        throw new ConceptError("FORBIDDEN", "Peran tidak diizinkan");
    }

    const url = new URL(req.url);
    let body: unknown;
    if (def.body) {
      const raw = await req.json().catch(() => ({}));
      body = def.body.parse(raw);
    }
    const query = def.query
      ? def.query.parse(Object.fromEntries(url.searchParams))
      : undefined;

    const r = await def.run({
      app,
      rt,
      req,
      session,
      user,
      role,
      body: body as never,
      query: query as never,
      params,
    });
    if (r.status === 204)
      return new Response(null, { status: 204, headers: r.headers });
    if (r.raw) return new Response(r.raw, { status: r.status, headers: r.headers });
    return Response.json(
      { data: r.data },
      { status: r.status, headers: r.headers },
    );
  } catch (e) {
    if (e instanceof ZodError)
      return errorResponse(
        400,
        "VALIDATION_FAILED",
        "Input tidak valid",
        e.issues.map((i) => ({ path: i.path.join("."), message: i.message })),
      );
    if (e instanceof ConceptError)
      return errorResponse(
        HTTP_STATUS[e.code],
        CODE_NAME[e.code] ?? e.code,
        e.message,
      );
    console.error(e);
    return errorResponse(500, "INTERNAL", "Terjadi kesalahan pada server");
  }
}

/** Membungkus definisi rute menjadi handler Next.js App Router. */
export function toNext(getRuntime: () => Runtime, def: RouteDef<never, never>) {
  return async (
    req: Request,
    ctx: { params: Promise<Record<string, string>> },
  ) => handle(getRuntime(), def, req, (await ctx?.params) ?? {});
}

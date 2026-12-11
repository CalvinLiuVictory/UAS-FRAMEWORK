export type ErrorCode = "NOT_FOUND" | "INVALID" | "CONFLICT" | "FORBIDDEN" | "UNAUTHENTICATED";

/** Dilempar saat `requires` sebuah aksi tidak terpenuhi. Route handler memetakan code ke status HTTP. */
export class ConceptError extends Error {
  constructor(public code: ErrorCode, message: string) {
    super(message);
    this.name = "ConceptError";
  }
}

export const HTTP_STATUS: Record<ErrorCode, number> = {
  INVALID: 400,
  UNAUTHENTICATED: 401,
  FORBIDDEN: 403,
  NOT_FOUND: 404,
  CONFLICT: 409,
};

export function requires(cond: unknown, code: ErrorCode, message: string): asserts cond {
  if (!cond) throw new ConceptError(code, message);
}

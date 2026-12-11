/** Mesin sync mini: bus kejadian untuk sync berpola `when Concept.action`. */
export type Handler = (args: unknown[], result: unknown) => Promise<void>;

export class Bus {
  private handlers = new Map<string, Handler[]>();
  on(key: string, h: Handler) {
    this.handlers.set(key, [...(this.handlers.get(key) ?? []), h]);
  }
  async emit(key: string, args: unknown[], result: unknown) {
    for (const h of this.handlers.get(key) ?? []) await h(args, result);
  }
}

/** Membungkus setiap aksi concept: setelah sukses, kirim `Concept.action` ke bus. */
export function instrument<T extends object>(name: string, concept: T, bus: Bus): T {
  const out: Record<string, unknown> = {};
  for (const [key, fn] of Object.entries(concept)) {
    if (typeof fn !== "function") { out[key] = fn; continue; }
    out[key] = async (...args: unknown[]) => {
      const result = await (fn as (...a: unknown[]) => unknown)(...args);
      await bus.emit(`${name}.${key}`, args, result);
      return result;
    };
  }
  return out as T;
}

import { randomUUID } from "node:crypto";

export type Clock = () => Date;
export const systemClock: Clock = () => new Date();
export const newId = (): string => randomUUID();

/** Penyimpanan satu tabel. Implementasi memori dipakai untuk tes. Adaptor Prisma menyusul. */
export interface Table<T extends { id: string }> {
  all(): Promise<T[]>;
  get(id: string): Promise<T | undefined>;
  insert(row: T): Promise<T>;
  update(id: string, patch: Partial<T>): Promise<T>;
  remove(id: string): Promise<void>;
}

export class MemoryTable<T extends { id: string }> implements Table<T> {
  private rows = new Map<string, T>();
  async all() { return [...this.rows.values()].map((r) => ({ ...r })); }
  async get(id: string) { const r = this.rows.get(id); return r ? { ...r } : undefined; }
  async insert(row: T) { this.rows.set(row.id, { ...row }); return { ...row }; }
  async update(id: string, patch: Partial<T>) {
    const cur = this.rows.get(id);
    if (!cur) throw new Error(`row ${id} tidak ada`);
    const next = { ...cur, ...patch };
    this.rows.set(id, next);
    return { ...next };
  }
  async remove(id: string) { this.rows.delete(id); }
}

import { randomBytes, scrypt as scryptCb, timingSafeEqual } from "node:crypto";
import { promisify } from "node:util";
import { requires } from "@/lib/errors";
import { type Clock, MemoryTable, newId, systemClock, type Table } from "@/lib/table";

const scrypt = promisify(scryptCb) as (pw: string, salt: Buffer, len: number) => Promise<Buffer>;
export type Role = "BUYER" | "SELLER" | "ADMIN";
export interface UserRow { id: string; name: string; email: string; passwordHash: string; role: Role; emailVerifiedAt?: Date; createdAt: Date }
export interface SessionRow { id: string; user: string; token: string; expiresAt: Date }
export interface VerificationTokenRow { id: string; token: string; userId: string; expiresAt: Date }

async function hash(pw: string) {
  const salt = randomBytes(16);
  return `${salt.toString("hex")}:${(await scrypt(pw, salt, 32)).toString("hex")}`;
}
async function check(pw: string, stored: string) {
  const [s, h] = stored.split(":");
  if (!s || !h) return false;
  const a = await scrypt(pw, Buffer.from(s, "hex"), 32);
  const b = Buffer.from(h, "hex");
  return a.length === b.length && timingSafeEqual(a, b);
}

export function createAuthentication(opts: { users?: Table<UserRow>; sessions?: Table<SessionRow>; tokens?: Table<VerificationTokenRow>; now?: Clock; sessionHours?: number; tokenHours?: number } = {}) {
  const us = opts.users ?? new MemoryTable<UserRow>();
  const ss = opts.sessions ?? new MemoryTable<SessionRow>();
  const ts = opts.tokens ?? new MemoryTable<VerificationTokenRow>();
  const now = opts.now ?? systemClock;
  const hours = (h: number) => new Date(now().getTime() + h * 3_600_000);
  const byEmail = async (email: string) => (await us.all()).find((u) => u.email === email.toLowerCase());
  const needUser = async (id: string) => { const u = await us.get(id); requires(u, "NOT_FOUND", "User tidak ada"); return u; };
  return {
    async register(name: string, email: string, password: string, role: string) {
      requires(role === "BUYER" || role === "SELLER", "INVALID", "Role harus BUYER atau SELLER");
      requires(name.trim() !== "" && password.length >= 8 && /^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(email), "INVALID", "Data registrasi tidak valid");
      requires(!(await byEmail(email)), "CONFLICT", "Email sudah dipakai");
      const u = await us.insert({ id: newId(), name, email: email.toLowerCase(), passwordHash: await hash(password), role, createdAt: now() });
      const token = randomBytes(24).toString("hex");
      await ts.insert({ id: newId(), token, userId: u.id, expiresAt: hours(opts.tokenHours ?? 24) });
      return { user: u.id, email: u.email, verificationToken: token };
    },
    async verifyEmail(token: string) {
      const t = (await ts.all()).find((x) => x.token === token);
      requires(t && t.expiresAt.getTime() >= now().getTime(), "INVALID", "Token tidak valid atau kedaluwarsa");
      const u = await needUser(t.userId);
      await us.update(u.id, { emailVerifiedAt: now() });
      await ts.remove(t.id);
      return { user: u.id, email: u.email };
    },
    async login(email: string, password: string) {
      const u = await byEmail(email);
      requires(u && (await check(password, u.passwordHash)), "UNAUTHENTICATED", "Email atau password salah");
      requires(u.emailVerifiedAt, "FORBIDDEN", "Email belum diverifikasi");
      const token = randomBytes(32).toString("hex");
      await ss.insert({ id: newId(), user: u.id, token, expiresAt: hours(opts.sessionHours ?? 24 * 7) });
      return token;
    },
    async logout(session: string) {
      const s = (await ss.all()).find((x) => x.token === session);
      requires(s, "NOT_FOUND", "Sesi tidak ada");
      await ss.remove(s.id);
    },
    async getUser(session: string) {
      const s = (await ss.all()).find((x) => x.token === session);
      requires(s && s.expiresAt.getTime() >= now().getTime(), "UNAUTHENTICATED", "Sesi tidak valid");
      return s.user;
    },
    async getRole(user: string): Promise<Role> { return (await needUser(user)).role; },
    async profile(user: string) {
      const u = await needUser(user);
      return { id: u.id, name: u.name, email: u.email, role: u.role };
    },
    async updateProfile(user: string, name: string) {
      await needUser(user);
      requires(name.trim() !== "" && name.trim().length <= 80, "INVALID", "Nama wajib diisi (maksimal 80 karakter)");
      await us.update(user, { name: name.trim() });
    },
    async changePassword(user: string, currentPassword: string, newPassword: string) {
      const u = await needUser(user);
      requires(await check(currentPassword, u.passwordHash), "UNAUTHENTICATED", "Password saat ini salah");
      requires(newPassword.length >= 8, "INVALID", "Password baru minimal 8 karakter");
      requires(newPassword !== currentPassword, "INVALID", "Password baru harus berbeda");
      await us.update(user, { passwordHash: await hash(newPassword) });
    },
    async deleteAccount(user: string, password: string) {
      const u = await needUser(user);
      requires(await check(password, u.passwordHash), "UNAUTHENTICATED", "Password salah");
      for (const s of await ss.all()) if (s.user === user) await ss.remove(s.id);
      await us.update(user, { name: "", email: `deleted-${user}`, passwordHash: "" });
    },
    /** Dipakai seed dan tes untuk membuat admin. Bukan aksi B4. */
    async createAdmin(name: string, email: string, password: string) {
      const u = await us.insert({ id: newId(), name, email: email.toLowerCase(), passwordHash: await hash(password), role: "ADMIN", emailVerifiedAt: now(), createdAt: now() });
      return u.id;
    },
  };
}
export type Authentication = ReturnType<typeof createAuthentication>;

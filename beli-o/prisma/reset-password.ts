import "dotenv/config";
import { randomBytes, scrypt as scryptCb } from "node:crypto";
import { promisify } from "node:util";
import { makeClient } from "../src/lib/db";

// Pakai: npx tsx prisma/reset-password.ts <email> <password-baru>
// Format hash sama dengan concept Authentication (salt:scrypt, hex).
const scrypt = promisify(scryptCb) as (pw: string, salt: Buffer, len: number) => Promise<Buffer>;

async function main() {
  const [email, password] = process.argv.slice(2);
  if (!email || !password || password.length < 8) { console.error("Pakai: npx tsx prisma/reset-password.ts <email> <password-min-8-karakter>"); process.exit(1); }
  const db = makeClient();
  const user = await db.user.findUnique({ where: { email: email.toLowerCase() } });
  if (!user) { console.error(`Akun ${email} tidak ditemukan.`); await db.$disconnect(); process.exit(1); }
  const salt = randomBytes(16);
  const passwordHash = `${salt.toString("hex")}:${(await scrypt(password, salt, 32)).toString("hex")}`;
  await db.user.update({ where: { id: user.id }, data: { passwordHash, emailVerifiedAt: user.emailVerifiedAt ?? new Date() } });
  console.log(`Password ${user.email} (${user.role}) diganti. Email terverifikasi.`);
  await db.$disconnect();
}
main();

import NextAuth from "next-auth";
import Credentials from "next-auth/providers/credentials";
import { getApp } from "@/lib/db";
import { allow, clientIp } from "@/lib/rate-limit";

type WithToken = { sessionToken?: string };

/**
 * Auth.js hanya menjadi lapisan cookie. Sumber kebenaran sesi tetap concept Authentication:
 * `authorize` memanggil `Authentication.login`, token sesinya disimpan di JWT, dan
 * setiap permintaan memakai token itu lewat `Authentication.getUser`.
 */
export const { handlers, auth } = NextAuth({
  session: { strategy: "jwt", maxAge: 60 * 60 * 24 * 7 },
  pages: { signIn: "/login" },
  trustHost: true,
  providers: [
    Credentials({
      credentials: { email: {}, password: {} },
      async authorize(c, request) {
        // Batasi percobaan login: 10 per menit per IP dan 10 per menit per email.
        if (!allow(`login:ip:${clientIp(request)}`, 10, 60_000) || !allow(`login:em:${String(c.email).toLowerCase()}`, 10, 60_000)) return null;
        try {
          const app = getApp();
          const sessionToken = await app.concepts.authentication.login(String(c.email), String(c.password));
          const id = await app.concepts.authentication.getUser(sessionToken);
          return { id, sessionToken } as { id: string } & WithToken;
        } catch {
          return null;
        }
      },
    }),
  ],
  callbacks: {
    jwt({ token, user }) {
      if (user) (token as WithToken).sessionToken = (user as WithToken).sessionToken;
      return token;
    },
    session({ session, token }) {
      (session as unknown as WithToken).sessionToken = (token as WithToken).sessionToken;
      return session;
    },
  },
  events: {
    async signOut(message) {
      const t = "token" in message ? (message.token as WithToken | null) : null;
      if (t?.sessionToken) await getApp().concepts.authentication.logout(t.sessionToken).catch(() => undefined);
    },
  },
});

export async function currentSessionToken(): Promise<string | undefined> {
  const s = (await auth()) as unknown as WithToken | null;
  return s?.sessionToken;
}

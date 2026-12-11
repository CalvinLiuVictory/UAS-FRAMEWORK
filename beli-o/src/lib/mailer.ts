/**
 * Pengiriman email verifikasi.
 * Bila RESEND_API_KEY dan MAIL_FROM diisi, email dikirim lewat Resend (REST, tanpa dependensi tambahan).
 * Tanpa itu, tautan dicetak ke log server (cukup untuk pengembangan dan demo).
 */
export async function sendVerificationEmail(email: string, token: string): Promise<void> {
  const base = process.env.APP_URL ?? "http://localhost:3000";
  const link = `${base}/api/auth/verify?token=${token}`;
  const key = process.env.RESEND_API_KEY;
  const from = process.env.MAIL_FROM;
  if (!key || !from) {
    console.log(`[verifikasi] ${email}: ${link}`);
    return;
  }
  const res = await fetch("https://api.resend.com/emails", {
    method: "POST",
    headers: { authorization: `Bearer ${key}`, "content-type": "application/json" },
    body: JSON.stringify({ from, to: [email], subject: "Verifikasi email Beli-O", html: `<p>Klik untuk memverifikasi akun Beli-O Anda:</p><p><a href="${link}">${link}</a></p>` }),
  });
  if (!res.ok) {
    console.error(`[verifikasi] gagal kirim email (${res.status}); tautan: ${link}`);
  }
}

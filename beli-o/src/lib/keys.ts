/**
 * Kunci terjemahan stabil, dipakai bertahap menggantikan kunci berupa teks Indonesia.
 * Pakai: t("cart.clear"). Mengubah redaksi cukup di sini, tanpa menyentuh pemanggil maupun kamus EN.
 * Kunci yang tidak terdaftar di sini tetap diperlakukan sebagai teks Indonesia (kamus src/lib/en).
 * Aturan nama: `area.nama`, huruf kecil/camelCase, satu titik.
 */
export const KEYS: Record<string, { id: string; en: string }> = {
  "cart.emptyHint": { id: "Tambahkan produk dari katalog.", en: "Add products from the catalog." },
  "cart.clear": { id: "Kosongkan keranjang", en: "Empty cart" },
  "cart.toCheckout": { id: "Lanjut ke checkout", en: "Continue to checkout" },
};
export const KEY_PATTERN = /^[a-z]+\.[a-zA-Z0-9]+$/;

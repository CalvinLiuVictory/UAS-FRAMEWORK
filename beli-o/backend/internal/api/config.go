package api

import (
	"net/http"
	"time"
)

// Config mengatur perilaku keamanan API. Nilai nol diganti bawaan yang aman.
type Config struct {
	FrontendOrigin          string        // satu-satunya origin yang diizinkan (CORS dan pemeriksaan CSRF)
	CookieSecure            bool          // true di produksi (HTTPS)
	SameSite                http.SameSite // bawaan Lax
	MaxBodyBytes            int64         // bawaan 1 MiB
	RequestTimeout          time.Duration // bawaan 15 detik
	GeneralPerMinute        int           // bawaan 300 per IP
	AuthPerMinute           int           // login, registrasi, verifikasi: bawaan 10 per IP
	WritePerMinute          int           // pembuatan pesanan: bawaan 30 per IP
	TrustProxy              bool          // percaya X-Forwarded-For (hanya di belakang proxy tepercaya)
	ExposeVerificationToken bool          // hanya demo: kembalikan token verifikasi (tanpa pengiriman email)
}

func (c *Config) defaults() {
	if c.SameSite == 0 {
		c.SameSite = http.SameSiteLaxMode
	}
	if c.MaxBodyBytes == 0 {
		c.MaxBodyBytes = 1 << 20
	}
	if c.RequestTimeout == 0 {
		c.RequestTimeout = 15 * time.Second
	}
	if c.GeneralPerMinute == 0 {
		c.GeneralPerMinute = 300
	}
	if c.AuthPerMinute == 0 {
		c.AuthPerMinute = 10
	}
	if c.WritePerMinute == 0 {
		c.WritePerMinute = 30
	}
}

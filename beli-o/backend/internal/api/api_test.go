package api

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"belio/internal/seed"
	"belio/internal/syncs"
)

const (
	pw     = "rahasia123"
	origin = "http://localhost:3000"
)

type client struct {
	t    *testing.T
	base string
	hc   *http.Client
}

func newServer(t *testing.T, mut func(*Config)) (*httptest.Server, *syncs.App) {
	t.Helper()
	app := syncs.New(syncs.NewConcepts(nil))
	if err := seed.Demo(app, pw); err != nil {
		t.Fatalf("seed: %v", err)
	}
	cfg := Config{FrontendOrigin: origin, ExposeVerificationToken: true}
	if mut != nil {
		mut(&cfg)
	}
	srv := httptest.NewServer(New(app, cfg))
	t.Cleanup(srv.Close)
	return srv, app
}

func newClient(t *testing.T, srv *httptest.Server) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: srv.URL, hc: &http.Client{Jar: jar}}
}

// do mengirim permintaan JSON. Origin frontend ditambahkan untuk metode yang mengubah data,
// seperti yang dilakukan browser; hdr dapat menimpanya.
func (c *client) do(method, path string, body any, hdr ...[2]string) (int, map[string]any, http.Header) {
	c.t.Helper()
	var rd io.Reader
	if s, isStr := body.(string); isStr {
		rd = strings.NewReader(s)
	} else if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.base+path, rd)
	if err != nil {
		c.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet {
		req.Header.Set("Origin", origin)
	}
	for _, h := range hdr {
		req.Header.Set(h[0], h[1])
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			c.t.Errorf("gagal menutup response body: %v", err)
		}
	}()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatalf("gagal membaca response body: %v", err)
	}
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	return resp.StatusCode, m, resp.Header
}

var pngBytes = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x00")

// upload mengirim multipart dengan satu field berkas, seperti formulir di browser.
func (c *client) upload(path, field string, data []byte) (int, map[string]any) {
	c.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile(field, "ktp.png")
	if err != nil {
		c.t.Fatal(err)
	}
	_, _ = fw.Write(data)
	_ = mw.Close()
	code, body, _ := c.do("POST", path, buf.String(), [2]string{"Content-Type", mw.FormDataContentType()})
	return code, body
}

// raw mengambil respons apa adanya (untuk gambar).
func (c *client) raw(path string) (int, []byte, http.Header) {
	c.t.Helper()
	resp, err := c.hc.Get(c.base + path)
	if err != nil {
		c.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	return resp.StatusCode, b, resp.Header
}

func (c *client) login(email string) {
	c.t.Helper()
	if code, body, _ := c.do("POST", "/api/v1/auth/login", map[string]string{"email": email, "password": pw}); code != 200 {
		c.t.Fatalf("login %s = %d %v", email, code, body)
	}
}

func get(m map[string]any, keys ...string) any {
	var cur any = m
	for _, k := range keys {
		mm, isMap := cur.(map[string]any)
		if !isMap {
			return nil
		}
		cur = mm[k]
	}
	return cur
}

func items(v any) []any { a, _ := v.([]any); return a }

func str(v any) string { s, _ := v.(string); return s }

func expect(t *testing.T, got, want int, msg string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: status = %d, ingin %d", msg, got, want)
	}
}

func errCode(m map[string]any) string { return str(get(m, "error", "code")) }

func TestHealthAndSecurityHeaders(t *testing.T) {
	srv, _ := newServer(t, func(c *Config) { c.CookieSecure = true })
	c := newClient(t, srv)
	code, _, hd := c.do("GET", "/healthz", nil)
	expect(t, code, 200, "healthz")
	for k, want := range map[string]string{
		"X-Content-Type-Options": "nosniff", "X-Frame-Options": "DENY", "Referrer-Policy": "no-referrer",
		"Cache-Control": "no-store", "Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'",
	} {
		if hd.Get(k) != want {
			t.Errorf("header %s = %q, ingin %q", k, hd.Get(k), want)
		}
	}
	if hd.Get("Strict-Transport-Security") == "" {
		t.Error("HSTS harus ada saat CookieSecure")
	}
}

func TestAuthFlow(t *testing.T) {
	srv, _ := newServer(t, nil)
	c := newClient(t, srv)
	reg := map[string]string{"name": "Dina", "email": "dina@kampus.ac.id", "password": pw, "role": "BUYER"}
	t.Run("register/requires_valid_input", func(t *testing.T) {
		code, body, _ := c.do("POST", "/api/v1/auth/register", map[string]string{"name": "", "email": "x", "password": "pendek", "role": "ADMIN"})
		expect(t, code, 400, "registrasi tidak valid")
		if errCode(body) != "VALIDATION_FAILED" || len(items(get(body, "error", "details"))) != 4 {
			t.Fatalf("galat = %v", body)
		}
	})
	var token string
	t.Run("register/effects_creates_account", func(t *testing.T) {
		code, body, _ := c.do("POST", "/api/v1/auth/register", reg)
		expect(t, code, 201, "registrasi")
		token = str(get(body, "data", "verificationToken"))
		if token == "" {
			t.Fatal("token verifikasi demo tidak ada")
		}
	})
	t.Run("register/requires_unique_email", func(t *testing.T) {
		code, body, _ := c.do("POST", "/api/v1/auth/register", reg)
		expect(t, code, 409, "email dipakai")
		if errCode(body) != "CONFLICT" {
			t.Fatalf("kode = %s", errCode(body))
		}
	})
	t.Run("login/requires_verified_email", func(t *testing.T) {
		code, _, _ := c.do("POST", "/api/v1/auth/login", map[string]string{"email": reg["email"], "password": pw})
		if code != 403 && code != 401 {
			t.Fatalf("login sebelum verifikasi = %d", code)
		}
	})
	t.Run("verify/requires_valid_token", func(t *testing.T) {
		code, _, _ := c.do("POST", "/api/v1/auth/verify", map[string]string{"token": "salah"})
		expect(t, code, 400, "token salah")
	})
	t.Run("verify/effects_verifies_email", func(t *testing.T) {
		code, _, _ := c.do("POST", "/api/v1/auth/verify", map[string]string{"token": token})
		expect(t, code, 204, "verifikasi")
	})
	t.Run("login/requires_correct_password", func(t *testing.T) {
		code, body, _ := c.do("POST", "/api/v1/auth/login", map[string]string{"email": reg["email"], "password": "salah-salah"}) // #nosec G101 -- password salah untuk pengujian autentikasi
		expect(t, code, 401, "kata sandi salah")
		if errCode(body) != "UNAUTHENTICATED" {
			t.Fatalf("kode = %s", errCode(body))
		}
	})
	t.Run("login/effects_sets_httponly_samesite_cookie", func(t *testing.T) {
		code, body, hd := c.do("POST", "/api/v1/auth/login", map[string]string{"email": reg["email"], "password": pw})
		expect(t, code, 200, "login")
		cookie := hd.Get("Set-Cookie")
		if !strings.Contains(cookie, "HttpOnly") || !strings.Contains(cookie, "SameSite=Lax") || !strings.Contains(cookie, "belio_session=") {
			t.Fatalf("cookie = %q", cookie)
		}
		if str(get(body, "data", "role")) != "BUYER" || strings.Contains(cookie, "Secure") {
			t.Fatalf("respons = %v, cookie = %q", body, cookie)
		}
	})
	t.Run("me/effects_returns_profile", func(t *testing.T) {
		code, body, _ := c.do("GET", "/api/v1/auth/me", nil)
		expect(t, code, 200, "me")
		if str(get(body, "data", "email")) != reg["email"] {
			t.Fatalf("profil = %v", body)
		}
	})
	t.Run("logout/effects_ends_session", func(t *testing.T) {
		code, _, _ := c.do("POST", "/api/v1/auth/logout", nil)
		expect(t, code, 204, "logout")
		code, body, _ := c.do("GET", "/api/v1/auth/me", nil)
		expect(t, code, 401, "me setelah logout")
		if errCode(body) != "UNAUTHENTICATED" {
			t.Fatalf("kode = %s", errCode(body))
		}
	})
}

func TestCookieSecureFlag(t *testing.T) {
	srv, _ := newServer(t, func(c *Config) { c.CookieSecure = true })
	c := newClient(t, srv)
	_, _, hd := c.do("POST", "/api/v1/auth/login", map[string]string{"email": "bima@kampus.ac.id", "password": pw})
	if !strings.Contains(hd.Get("Set-Cookie"), "Secure") {
		t.Fatalf("cookie harus Secure: %q", hd.Get("Set-Cookie"))
	}
}

func TestCSRFAndCORS(t *testing.T) {
	srv, _ := newServer(t, nil)
	c := newClient(t, srv)
	c.login("bima@kampus.ac.id")
	t.Run("csrf/requires_allowed_origin_for_unsafe_methods", func(t *testing.T) {
		code, body, _ := c.do("POST", "/api/v1/cart/items", map[string]any{"itemId": "x", "quantity": 1}, [2]string{"Origin", "https://jahat.example"})
		expect(t, code, 403, "origin asing")
		if errCode(body) != "CSRF_REJECTED" {
			t.Fatalf("kode = %s", errCode(body))
		}
	})
	t.Run("csrf/requires_origin_when_session_cookie_present", func(t *testing.T) {
		code, _, _ := c.do("POST", "/api/v1/cart/items", map[string]any{"itemId": "x", "quantity": 1}, [2]string{"Origin", ""})
		expect(t, code, 403, "tanpa origin")
	})
	t.Run("csrf/accepts_referer_of_allowed_origin", func(t *testing.T) {
		code, _, _ := c.do("DELETE", "/api/v1/cart", nil, [2]string{"Origin", ""}, [2]string{"Referer", origin + "/cart"})
		expect(t, code, 204, "referer sah")
	})
	t.Run("csrf/rejects_invalid_referer", func(t *testing.T) {
		code, _, _ := c.do("DELETE", "/api/v1/cart", nil, [2]string{"Origin", ""}, [2]string{"Referer", "bukan-url"})
		expect(t, code, 403, "referer rusak")
	})
	t.Run("cors/effects_allows_only_frontend_origin", func(t *testing.T) {
		_, _, hd := c.do("GET", "/api/v1/categories", nil, [2]string{"Origin", origin})
		if hd.Get("Access-Control-Allow-Origin") != origin || hd.Get("Access-Control-Allow-Credentials") != "true" {
			t.Fatalf("header CORS = %v", hd)
		}
		_, _, hd = c.do("GET", "/api/v1/categories", nil, [2]string{"Origin", "https://jahat.example"})
		if hd.Get("Access-Control-Allow-Origin") != "" {
			t.Fatal("origin asing tidak boleh diizinkan")
		}
	})
	t.Run("cors/effects_preflight", func(t *testing.T) {
		code, _, hd := c.do("OPTIONS", "/api/v1/products", nil, [2]string{"Origin", origin})
		expect(t, code, 204, "preflight")
		if !strings.Contains(hd.Get("Access-Control-Allow-Methods"), "PATCH") {
			t.Fatalf("metode = %q", hd.Get("Access-Control-Allow-Methods"))
		}
		code, _, _ = c.do("OPTIONS", "/api/v1/products", nil, [2]string{"Origin", "https://jahat.example"})
		expect(t, code, 403, "preflight asing")
	})
}

func TestRateLimit(t *testing.T) {
	srv, _ := newServer(t, func(c *Config) { c.AuthPerMinute = 3 })
	c := newClient(t, srv)
	bad := map[string]string{"email": "bima@kampus.ac.id", "password": "salah-salah"} // #nosec G101 -- kredensial palsu untuk pengujian rate limit
	for i := 0; i < 3; i++ {
		code, _, _ := c.do("POST", "/api/v1/auth/login", bad)
		expect(t, code, 401, "percobaan login")
	}
	code, body, hd := c.do("POST", "/api/v1/auth/login", bad)
	expect(t, code, 429, "login ke-4")
	if errCode(body) != "RATE_LIMITED" || hd.Get("Retry-After") == "" {
		t.Fatalf("respons = %v, Retry-After = %q", body, hd.Get("Retry-After"))
	}
	code, _, _ = c.do("POST", "/api/v1/auth/register", map[string]string{"name": "A", "email": "a@a.id", "password": pw, "role": "BUYER"})
	expect(t, code, 429, "registrasi memakai batas yang sama")
}

func TestRateLimiterWindow(t *testing.T) {
	l := newLimiter(2, time.Minute)
	now := l.now()
	l.now = func() time.Time { return now }
	for i := 0; i < 2; i++ {
		if ok, _ := l.allow("k"); !ok {
			t.Fatal("dua permintaan pertama harus lolos")
		}
	}
	if ok, retry := l.allow("k"); ok || retry < 1 {
		t.Fatalf("permintaan ke-3: ok=%v retry=%d", ok, retry)
	}
	if ok, _ := l.allow("lain"); !ok {
		t.Fatal("kunci lain tidak terpengaruh")
	}
	now = now.Add(61 * time.Second)
	if ok, _ := l.allow("k"); !ok {
		t.Fatal("jendela baru harus mengizinkan lagi")
	}
}

func TestBodyValidation(t *testing.T) {
	srv, _ := newServer(t, func(c *Config) { c.MaxBodyBytes = 200 })
	c := newClient(t, srv)
	c.login("sari@kampus.ac.id")
	t.Run("body/requires_size_under_limit", func(t *testing.T) {
		code, body, _ := c.do("POST", "/api/v1/products", map[string]string{"title": strings.Repeat("a", 400)})
		expect(t, code, 413, "body besar")
		if errCode(body) != "PAYLOAD_TOO_LARGE" {
			t.Fatalf("kode = %s", errCode(body))
		}
	})
	t.Run("body/requires_json_content_type", func(t *testing.T) {
		code, _, _ := c.do("POST", "/api/v1/products", `{"title":"x"}`, [2]string{"Content-Type", "text/plain"})
		expect(t, code, 415, "content-type")
	})
	t.Run("body/rejects_unknown_fields", func(t *testing.T) {
		code, _, _ := c.do("POST", "/api/v1/products", `{"title":"x","priceIdr":10,"isAdmin":true}`)
		expect(t, code, 400, "field asing")
	})
	t.Run("body/rejects_trailing_json_and_malformed_json", func(t *testing.T) {
		code, _, _ := c.do("POST", "/api/v1/products", `{"title":"x"}{"a":1}`)
		expect(t, code, 400, "JSON ganda")
		code, _, _ = c.do("POST", "/api/v1/products", `{"title":`)
		expect(t, code, 400, "JSON rusak")
	})
	t.Run("validation/reports_every_invalid_field", func(t *testing.T) {
		code, body, _ := c.do("POST", "/api/v1/products", map[string]any{"title": "", "priceIdr": 0, "stock": -1, "imageUrl": "ftp://x", "categoryIds": []string{"!!"}})
		expect(t, code, 400, "produk tidak valid")
		if len(items(get(body, "error", "details"))) != 5 {
			t.Fatalf("detail = %v", body)
		}
	})
	t.Run("validation/rejects_bad_path_and_query_parameters", func(t *testing.T) {
		code, _, _ := c.do("GET", "/api/v1/products/bad%20id", nil)
		expect(t, code, 400, "id tidak valid")
		code, _, _ = c.do("GET", "/api/v1/products?pageSize=51", nil)
		expect(t, code, 400, "pageSize")
		code, _, _ = c.do("GET", "/api/v1/products?community=ya", nil)
		expect(t, code, 400, "community")
		code, _, _ = c.do("GET", "/api/v1/products?minPriceIdr=abc", nil)
		expect(t, code, 400, "minPriceIdr")
	})
}

func TestAuthorization(t *testing.T) {
	srv, _ := newServer(t, nil)
	guest, buyer, seller, admin := newClient(t, srv), newClient(t, srv), newClient(t, srv), newClient(t, srv)
	buyer.login("bima@kampus.ac.id")
	seller.login("sari@kampus.ac.id")
	admin.login("admin@belio.test")
	cases := []struct {
		name   string
		c      *client
		method string
		path   string
		body   any
		want   int
	}{
		{"requires_login_for_cart", guest, "GET", "/api/v1/cart", nil, 401},
		{"requires_login_for_orders", guest, "GET", "/api/v1/orders", nil, 401},
		{"requires_buyer_role_for_cart", seller, "GET", "/api/v1/cart", nil, 403},
		{"requires_seller_role_for_creating_products", buyer, "POST", "/api/v1/products", map[string]any{"title": "x", "priceIdr": 10, "stock": 1}, 403},
		{"requires_seller_role_for_stats", buyer, "GET", "/api/v1/seller/stats", nil, 403},
		{"requires_admin_role_for_takedown", seller, "POST", "/api/v1/admin/products/abc/takedown", map[string]string{"reason": "x"}, 403},
		{"requires_admin_role_for_summary", buyer, "GET", "/api/v1/admin/summary", nil, 403},
		{"requires_admin_role_for_verifications", seller, "GET", "/api/v1/admin/verifications", nil, 403},
		{"requires_buyer_role_for_placing_orders", seller, "POST", "/api/v1/orders", map[string]string{"handoverType": "ADDRESS", "paymentMethod": "COD", "address": "x"}, 403},
		{"requires_seller_role_for_accepting_orders", buyer, "POST", "/api/v1/orders/abc/accept", nil, 403},
		{"allows_admin_summary", admin, "GET", "/api/v1/admin/summary", nil, 200},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, body, _ := tc.c.do(tc.method, tc.path, tc.body)
			if code != tc.want {
				t.Fatalf("status = %d (%v), ingin %d", code, body, tc.want)
			}
		})
	}
	t.Run("requires_ownership_for_product_updates", func(t *testing.T) {
		_, body, _ := guest.do("GET", "/api/v1/products?q=Jaket", nil)
		other := str(get(items(get(body, "data"))[0].(map[string]any), "id")) // milik Rudi
		code, _, _ := seller.do("PATCH", "/api/v1/products/"+other, map[string]any{"title": "Curian", "priceIdr": 1, "stock": 1})
		expect(t, code, 403, "ubah produk orang lain")
	})
	t.Run("invalid_session_cookie_is_rejected", func(t *testing.T) {
		code, _, _ := guest.do("GET", "/api/v1/auth/me", nil, [2]string{"Cookie", "belio_session=palsu"})
		expect(t, code, 401, "cookie palsu")
	})
}

func TestProductLifecycle(t *testing.T) {
	srv, _ := newServer(t, nil)
	guest, seller, admin := newClient(t, srv), newClient(t, srv), newClient(t, srv)
	seller.login("sari@kampus.ac.id")
	admin.login("admin@belio.test")
	var id string
	t.Run("create/effects_returns_id", func(t *testing.T) {
		code, body, _ := seller.do("POST", "/api/v1/products", map[string]any{"title": "Meja Lipat", "description": "Kayu", "priceIdr": 150000, "stock": 2, "imageUrl": "https://img.example/a.jpg"})
		expect(t, code, 201, "buat produk")
		id = str(get(body, "data", "id"))
	})
	t.Run("browse/effects_searches_with_pagination", func(t *testing.T) {
		code, body, _ := guest.do("GET", "/api/v1/products?q=meja&page=1&pageSize=5", nil)
		expect(t, code, 200, "cari")
		if len(items(get(body, "data"))) != 1 || get(body, "page") != float64(1) {
			t.Fatalf("hasil = %v", body)
		}
		_, body, _ = guest.do("GET", "/api/v1/products?pageSize=2&page=2", nil)
		if len(items(get(body, "data"))) != 2 {
			t.Fatalf("halaman 2 = %v", body)
		}
	})
	t.Run("update/effects_changes_product", func(t *testing.T) {
		code, body, _ := seller.do("PATCH", "/api/v1/products/"+id, map[string]any{"title": "Meja Lipat Besar", "priceIdr": 160000, "stock": 3})
		expect(t, code, 200, "ubah")
		if str(get(body, "data", "title")) != "Meja Lipat Besar" {
			t.Fatalf("produk = %v", body)
		}
	})
	t.Run("archive/requires_status_active_and_hides_from_public", func(t *testing.T) {
		code, _, _ := seller.do("POST", "/api/v1/products/"+id+"/archive", nil)
		expect(t, code, 200, "arsip")
		code, _, _ = seller.do("POST", "/api/v1/products/"+id+"/archive", nil)
		expect(t, code, 409, "arsip dua kali")
		code, _, _ = guest.do("GET", "/api/v1/products/"+id, nil)
		expect(t, code, 404, "tamu melihat produk arsip")
		code, _, _ = seller.do("GET", "/api/v1/products/"+id, nil)
		expect(t, code, 200, "pemilik melihat produk arsip")
		code, _, _ = seller.do("POST", "/api/v1/products/"+id+"/unarchive", nil)
		expect(t, code, 200, "aktifkan")
	})
	t.Run("seller_list/effects_filters_by_status", func(t *testing.T) {
		_, body, _ := seller.do("GET", "/api/v1/seller/products?status=ACTIVE", nil)
		if len(items(get(body, "data"))) != 4 {
			t.Fatalf("produk aktif = %v", body)
		}
		code, _, _ := seller.do("GET", "/api/v1/seller/products?status=X", nil)
		expect(t, code, 400, "status tidak dikenal")
	})
	t.Run("takedown/requires_reason_and_effects_hides_product", func(t *testing.T) {
		code, _, _ := admin.do("POST", "/api/v1/admin/products/"+id+"/takedown", map[string]string{"reason": ""})
		expect(t, code, 400, "alasan kosong")
		code, _, _ = admin.do("POST", "/api/v1/admin/products/"+id+"/takedown", map[string]string{"reason": "melanggar"})
		expect(t, code, 204, "turunkan")
		code, _, _ = admin.do("POST", "/api/v1/admin/products/"+id+"/takedown", map[string]string{"reason": "lagi"})
		expect(t, code, 409, "turunkan dua kali")
		code, _, _ = seller.do("PATCH", "/api/v1/products/"+id, map[string]any{"title": "x", "priceIdr": 1, "stock": 1})
		expect(t, code, 409, "ubah produk yang diturunkan")
	})
	t.Run("categories/effects_lists_categories", func(t *testing.T) {
		_, body, _ := guest.do("GET", "/api/v1/categories", nil)
		if len(items(get(body, "data"))) != 9 {
			t.Fatalf("kategori = %v", body)
		}
	})
}

func TestShoppingFlow(t *testing.T) {
	srv, _ := newServer(t, nil)
	guest, bima, citra, sari, admin := newClient(t, srv), newClient(t, srv), newClient(t, srv), newClient(t, srv), newClient(t, srv)
	bima.login("bima@kampus.ac.id")
	citra.login("citra@kampus.ac.id")
	sari.login("sari@kampus.ac.id")
	admin.login("admin@belio.test")

	_, body, _ := guest.do("GET", "/api/v1/products?q=kalkulus", nil)
	calc := str(get(items(get(body, "data"))[0].(map[string]any), "id"))

	t.Run("cart/requires_valid_quantity_and_stock", func(t *testing.T) {
		code, _, _ := bima.do("POST", "/api/v1/cart/items", map[string]any{"itemId": calc, "quantity": 0})
		expect(t, code, 400, "quantity 0")
		code, body, _ := bima.do("POST", "/api/v1/cart/items", map[string]any{"itemId": calc, "quantity": 50})
		expect(t, code, 409, "stok kurang")
		if errCode(body) != "CONFLICT" {
			t.Fatalf("kode = %s", errCode(body))
		}
	})
	t.Run("cart/effects_add_update_remove", func(t *testing.T) {
		code, _, _ := bima.do("POST", "/api/v1/cart/items", map[string]any{"itemId": calc, "quantity": 2})
		expect(t, code, 201, "tambah")
		_, body, _ := bima.do("GET", "/api/v1/cart", nil)
		line := items(get(body, "data"))[0].(map[string]any)
		if str(line["title"]) != "Kalkulus Edisi 9" || line["quantity"] != float64(2) {
			t.Fatalf("keranjang = %v", body)
		}
		lineID := str(line["id"])
		code, _, _ = bima.do("PATCH", "/api/v1/cart/items/"+lineID, map[string]int{"quantity": 3})
		expect(t, code, 200, "ubah jumlah")
		code, _, _ = bima.do("DELETE", "/api/v1/cart/items/"+lineID, nil)
		expect(t, code, 204, "hapus")
		code, _, _ = bima.do("DELETE", "/api/v1/cart/items/"+lineID, nil)
		expect(t, code, 404, "hapus lagi")
		code, _, _ = bima.do("POST", "/api/v1/cart/items", map[string]any{"itemId": calc, "quantity": 2})
		expect(t, code, 201, "tambah lagi")
	})
	t.Run("quote/effects_computes_totals", func(t *testing.T) {
		code, body, _ := bima.do("POST", "/api/v1/orders/quote", map[string]string{"handoverType": "MEETING_POINT"})
		expect(t, code, 200, "kutipan")
		if get(items(get(body, "data"))[0].(map[string]any), "totalIdr") != float64(171250) {
			t.Fatalf("kutipan = %v", body)
		}
		code, _, _ = bima.do("POST", "/api/v1/orders/quote", map[string]string{"handoverType": "KURIR"})
		expect(t, code, 400, "tipe tidak valid")
	})
	var point string
	t.Run("handover_points/effects_lists_community_points", func(t *testing.T) {
		_, body, _ := bima.do("GET", "/api/v1/handover-points", nil)
		if len(items(get(body, "data"))) != 3 {
			t.Fatalf("titik temu = %v", body)
		}
		point = str(items(get(body, "data"))[0].(map[string]any)["id"])
	})
	var orderID, orderItem string
	t.Run("place/requires_valid_input_and_effects_creates_order", func(t *testing.T) {
		code, _, _ := bima.do("POST", "/api/v1/orders", map[string]string{"handoverType": "MEETING_POINT", "paymentMethod": "CASH"})
		expect(t, code, 400, "metode bayar")
		code, _, _ = bima.do("POST", "/api/v1/orders", map[string]string{"handoverType": "MEETING_POINT", "handoverPointId": "zzzz", "paymentMethod": "COD"})
		expect(t, code, 400, "titik temu tidak dikenal")
		code, body, _ := bima.do("POST", "/api/v1/orders", map[string]string{"handoverType": "MEETING_POINT", "handoverPointId": point, "paymentMethod": "COD"})
		expect(t, code, 201, "buat pesanan")
		ids := items(get(body, "data", "orderIds"))
		if len(ids) != 1 {
			t.Fatalf("pesanan = %v", body)
		}
		orderID = str(ids[0])
		_, body, _ = bima.do("GET", "/api/v1/cart", nil)
		if len(items(get(body, "data"))) != 0 {
			t.Fatal("keranjang harus kosong setelah memesan")
		}
	})
	t.Run("orders/requires_party_of_order_to_view", func(t *testing.T) {
		code, _, _ := citra.do("GET", "/api/v1/orders/"+orderID, nil)
		expect(t, code, 404, "pembeli lain")
		code, body, _ := bima.do("GET", "/api/v1/orders/"+orderID, nil)
		expect(t, code, 200, "pemilik")
		orderItem = str(items(get(body, "data", "items"))[0].(map[string]any)["id"])
		code, body, _ = sari.do("GET", "/api/v1/orders?status=PENDING&page=1&pageSize=10", nil)
		expect(t, code, 200, "daftar penjual")
		if len(items(get(body, "data"))) != 1 || get(body, "total") != float64(1) {
			t.Fatalf("daftar = %v", body)
		}
		code, _, _ = sari.do("GET", "/api/v1/orders?status=APA", nil)
		expect(t, code, 400, "status tidak dikenal")
	})
	t.Run("progress/requires_correct_actor_and_status", func(t *testing.T) {
		code, _, _ := bima.do("POST", "/api/v1/orders/"+orderID+"/accept", nil)
		expect(t, code, 403, "pembeli menerima pesanan")
		code, _, _ = sari.do("POST", "/api/v1/orders/"+orderID+"/ready", nil)
		expect(t, code, 409, "siap sebelum diterima")
		code, body, _ := sari.do("POST", "/api/v1/orders/"+orderID+"/accept", nil)
		expect(t, code, 200, "terima")
		if str(get(body, "data", "status")) != "ACCEPTED" {
			t.Fatalf("pesanan = %v", body)
		}
		code, _, _ = sari.do("POST", "/api/v1/orders/"+orderID+"/ready", nil)
		expect(t, code, 200, "siap")
		code, _, _ = sari.do("POST", "/api/v1/orders/"+orderID+"/received", nil)
		expect(t, code, 403, "penjual menandai diterima")
		code, body, _ = bima.do("POST", "/api/v1/orders/"+orderID+"/received", nil)
		expect(t, code, 200, "diterima")
		if str(get(body, "data", "paymentStatus")) != "CONFIRMED" {
			t.Fatalf("COD harus terkonfirmasi: %v", body)
		}
		code, _, _ = bima.do("POST", "/api/v1/orders/"+orderID+"/cancel", nil)
		expect(t, code, 409, "batal setelah diterima")
	})
	t.Run("notifications/effects_lists_and_marks_read", func(t *testing.T) {
		_, body, _ := bima.do("GET", "/api/v1/notifications", nil)
		if get(body, "data", "unread").(float64) < 2 {
			t.Fatalf("notifikasi = %v", body)
		}
		first := str(items(get(body, "data", "items"))[0].(map[string]any)["id"])
		code, _, _ := bima.do("POST", "/api/v1/notifications/"+first+"/read", nil)
		expect(t, code, 204, "tandai dibaca")
		code, _, _ = bima.do("POST", "/api/v1/notifications/read-all", nil)
		expect(t, code, 204, "tandai semua")
		_, body, _ = bima.do("GET", "/api/v1/notifications", nil)
		if get(body, "data", "unread") != float64(0) {
			t.Fatalf("masih ada belum dibaca: %v", body)
		}
	})
	t.Run("reviews/requires_received_item_and_effects_creates_review", func(t *testing.T) {
		code, _, _ := citra.do("POST", "/api/v1/reviews", map[string]any{"orderItemId": orderItem, "productId": calc, "rating": 5, "comment": "bagus"})
		expect(t, code, 403, "bukan pembeli barang")
		code, _, _ = bima.do("POST", "/api/v1/reviews", map[string]any{"orderItemId": orderItem, "productId": calc, "rating": 6, "comment": "x"})
		expect(t, code, 400, "rating di luar rentang")
		code, _, _ = bima.do("POST", "/api/v1/reviews", map[string]any{"orderItemId": orderItem, "productId": calc, "rating": 5, "comment": "bagus"})
		expect(t, code, 201, "ulasan")
		_, body, _ := guest.do("GET", "/api/v1/products/"+calc+"/reviews", nil)
		if len(items(get(body, "data"))) != 1 {
			t.Fatalf("ulasan = %v", body)
		}
		_, body, _ = sari.do("GET", "/api/v1/seller/reviews", nil)
		rid := str(items(get(body, "data"))[0].(map[string]any)["id"])
		code, _, _ = sari.do("POST", "/api/v1/seller/reviews/"+rid+"/reply", map[string]string{"text": "Terima kasih"})
		expect(t, code, 204, "balas")
		code, _, _ = admin.do("DELETE", "/api/v1/admin/reviews/"+rid, nil)
		expect(t, code, 204, "hapus ulasan")
	})
	t.Run("stats_and_summary/effects_reflect_completed_order", func(t *testing.T) {
		_, body, _ := sari.do("GET", "/api/v1/seller/stats", nil)
		if get(body, "data", "completedOrders") != float64(1) || get(body, "data", "earnedIdr") != float64(170000) {
			t.Fatalf("statistik = %v", body)
		}
		_, body, _ = admin.do("GET", "/api/v1/admin/summary", nil)
		if get(body, "data", "orderCount") != float64(1) {
			t.Fatalf("ringkasan = %v", body)
		}
		code, _, _ := admin.do("GET", "/api/v1/admin/summary?from=kemarin", nil)
		expect(t, code, 400, "tanggal tidak valid")
	})
	t.Run("cancel/effects_restores_stock", func(t *testing.T) {
		bima.do("POST", "/api/v1/cart/items", map[string]any{"itemId": calc, "quantity": 1})
		_, body, _ := bima.do("POST", "/api/v1/orders", map[string]string{"handoverType": "ADDRESS", "address": "Jl. Kos 5", "paymentMethod": "TRANSFER_SIM"})
		id := str(items(get(body, "data", "orderIds"))[0])
		code, _, _ := bima.do("POST", "/api/v1/orders/"+id+"/report-payment", nil)
		expect(t, code, 200, "lapor bayar")
		code, _, _ = sari.do("POST", "/api/v1/orders/"+id+"/confirm-payment", nil)
		expect(t, code, 200, "konfirmasi bayar")
		code, body, _ = bima.do("POST", "/api/v1/orders/"+id+"/cancel", nil)
		expect(t, code, 200, "batal")
		if str(get(body, "data", "status")) != "CANCELLED" {
			t.Fatalf("pesanan = %v", body)
		}
		_, body, _ = guest.do("GET", "/api/v1/products/"+calc, nil)
		if get(body, "data", "stock") != float64(1) {
			t.Fatalf("stok = %v", body)
		}
	})
}

func TestCategoriesSortedWithLainnyaLast(t *testing.T) {
	srv, _ := newServer(t, nil)
	_, body, _ := newClient(t, srv).do("GET", "/api/v1/categories", nil)
	var names []string
	for _, c := range items(get(body, "data")) {
		names = append(names, str(c.(map[string]any)["name"]))
	}
	want := "Buku & Alat Tulis|Elektronik|Fesyen|Hobi & Olahraga|Jasa|Kecantikan & Kesehatan|Makanan & Minuman|Perlengkapan Kos|Lainnya"
	if strings.Join(names, "|") != want {
		t.Fatalf("kategori = %v", names)
	}
}

func TestPromotionVerificationAndPreferences(t *testing.T) {
	srv, _ := newServer(t, nil)
	guest, bima, sari, admin := newClient(t, srv), newClient(t, srv), newClient(t, srv), newClient(t, srv)
	bima.login("bima@kampus.ac.id")
	sari.login("sari@kampus.ac.id")
	admin.login("admin@belio.test")
	_, body, _ := guest.do("GET", "/api/v1/products?q=lampu", nil)
	lamp := str(items(get(body, "data"))[0].(map[string]any)["id"])

	t.Run("promotion/requires_valid_duration_and_effects_labels_product", func(t *testing.T) {
		code, _, _ := sari.do("POST", "/api/v1/promotions", map[string]any{"listingId": lamp, "durationDays": 0})
		expect(t, code, 400, "durasi 0")
		code, body, _ := sari.do("POST", "/api/v1/promotions", map[string]any{"listingId": lamp, "durationDays": 7})
		expect(t, code, 201, "ajukan promosi")
		pid := str(get(body, "data", "id"))
		_, body, _ = guest.do("GET", "/api/v1/products?q=lampu", nil)
		if get(items(get(body, "data"))[0].(map[string]any), "promoted") != true {
			t.Fatalf("produk = %v", body)
		}
		code, _, _ = sari.do("POST", "/api/v1/promotions", map[string]any{"listingId": lamp, "durationDays": 7})
		expect(t, code, 409, "promosi ganda")
		code, _, _ = sari.do("DELETE", "/api/v1/promotions/"+pid, nil)
		expect(t, code, 204, "batalkan")
		_, body, _ = sari.do("GET", "/api/v1/seller/promotions", nil)
		if len(items(get(body, "data"))) != 1 {
			t.Fatalf("promosi = %v", body)
		}
	})
	t.Run("promotion_settings/requires_admin_and_valid_range", func(t *testing.T) {
		code, _, _ := admin.do("PATCH", "/api/v1/admin/promotion-settings", map[string]int{"smallSellerSharePercent": 150})
		expect(t, code, 400, "di atas 100")
		code, _, _ = admin.do("PATCH", "/api/v1/admin/promotion-settings", map[string]int{})
		expect(t, code, 400, "kosong")
		code, body, _ := admin.do("PATCH", "/api/v1/admin/promotion-settings", map[string]int{"smallSellerSharePercent": 40, "totalSlots": 8})
		expect(t, code, 200, "atur")
		if get(body, "data", "totalSlots") != float64(8) {
			t.Fatalf("pengaturan = %v", body)
		}
		code, _, _ = sari.do("PATCH", "/api/v1/admin/promotion-settings", map[string]int{"totalSlots": 3})
		expect(t, code, 403, "penjual mengatur")
		code, _, _ = admin.do("GET", "/api/v1/admin/promotion-settings", nil)
		expect(t, code, 200, "baca pengaturan")
	})
	t.Run("verification/effects_submit_then_approve_or_reject", func(t *testing.T) {
		code, _ := sari.upload("/api/v1/seller/verification", "file", []byte("<html>bukan gambar</html>"))
		expect(t, code, 400, "bukan gambar")
		code, _ = sari.upload("/api/v1/seller/verification", "lain", pngBytes)
		expect(t, code, 400, "field salah")
		code, _ = sari.upload("/api/v1/seller/verification", "file", append(append([]byte{}, pngBytes...), make([]byte, 4<<20)...))
		expect(t, code, 413, "terlalu besar")
		code, body := sari.upload("/api/v1/seller/verification", "file", pngBytes)
		expect(t, code, 201, "kirim foto KTP")
		code, _ = sari.upload("/api/v1/seller/verification", "file", pngBytes)
		expect(t, code, 409, "pengajuan ganda")
		vid := str(get(body, "data", "id"))
		_, body, _ = sari.do("GET", "/api/v1/seller/verification", nil)
		if str(get(body, "data", "status")) != "PENDING" {
			t.Fatalf("status = %v", body)
		}
		_, body, _ = admin.do("GET", "/api/v1/admin/verifications?status=PENDING&email=SARI@", nil)
		if len(items(get(body, "data"))) != 1 {
			t.Fatalf("antrean = %v", body)
		}
		row := items(get(body, "data"))[0].(map[string]any)
		if row["sellerName"] != "Sari Dewi" || row["sellerEmail"] != "sari@kampus.ac.id" {
			t.Fatalf("baris = %v", row)
		}
		_, body, _ = admin.do("GET", "/api/v1/admin/verifications?email=rudi", nil)
		if len(items(get(body, "data"))) != 0 {
			t.Fatalf("filter email = %v", body)
		}

		url := str(row["evidenceUrl"])
		for _, c := range []*client{admin, sari} {
			code, got, hd := c.raw(url)
			expect(t, code, 200, "dokumen")
			if !bytes.Equal(got, pngBytes) || hd.Get("Content-Type") != "image/png" || hd.Get("Cache-Control") != "private, no-store" {
				t.Fatalf("dokumen: %q %v", got, hd)
			}
		}
		rudi := newClient(t, srv)
		rudi.login("rudi@kampus.ac.id")
		for want, c := range map[int]*client{404: rudi, 403: bima, 401: guest} {
			code, _, _ := c.raw(url)
			expect(t, code, want, "akses dokumen")
		}
		code, _, _ = admin.do("POST", "/api/v1/admin/verifications/"+vid+"/reject", map[string]string{"reason": ""})
		expect(t, code, 400, "alasan kosong")
		code, _, _ = admin.do("POST", "/api/v1/admin/verifications/"+vid+"/approve", nil)
		expect(t, code, 204, "setujui")
		_, body, _ = guest.do("GET", "/api/v1/products?verified=true", nil)
		if len(items(get(body, "data"))) != 3 {
			t.Fatalf("produk terverifikasi = %v", body)
		}
	})
	t.Run("preferences_and_recommendations/effects_respect_consent", func(t *testing.T) {
		_, body, _ := bima.do("GET", "/api/v1/preferences", nil)
		if get(body, "data", "personalizationEnabled") != false {
			t.Fatalf("preferensi = %v", body)
		}
		_, body, _ = bima.do("GET", "/api/v1/recommendations", nil)
		if len(items(get(body, "data"))) != 0 {
			t.Fatal("tanpa persetujuan, rekomendasi harus kosong")
		}
		code, _, _ := bima.do("PATCH", "/api/v1/preferences", map[string]any{"promoNotificationFrequency": "SETIAP_HARI"})
		expect(t, code, 400, "frekuensi tidak dikenal")
		code, _, _ = bima.do("PATCH", "/api/v1/preferences", map[string]any{})
		expect(t, code, 400, "kosong")
		code, body, _ = bima.do("PATCH", "/api/v1/preferences", map[string]any{"personalizationEnabled": true, "promoNotificationFrequency": "WEEKLY"})
		expect(t, code, 200, "ubah preferensi")
		if get(body, "data", "personalizationEnabled") != true {
			t.Fatalf("preferensi = %v", body)
		}
		code, _, _ = bima.do("GET", "/api/v1/recommendations", nil)
		expect(t, code, 200, "rekomendasi")
	})
}

func TestAccountEndpoints(t *testing.T) {
	srv, _ := newServer(t, nil)
	admin, citra := newClient(t, srv), newClient(t, srv)
	admin.login("admin@belio.test")
	citra.login("citra@kampus.ac.id")
	t.Run("profile/effects_updates_name", func(t *testing.T) {
		code, _, _ := citra.do("PATCH", "/api/v1/account/profile", map[string]string{"name": ""})
		expect(t, code, 400, "nama kosong")
		code, body, _ := citra.do("PATCH", "/api/v1/account/profile", map[string]string{"name": "Citra L."})
		expect(t, code, 200, "ubah nama")
		if str(get(body, "data", "name")) != "Citra L." {
			t.Fatalf("profil = %v", body)
		}
	})
	t.Run("password/requires_current_password", func(t *testing.T) {
		code, _, _ := citra.do("POST", "/api/v1/account/password", map[string]string{"currentPassword": "salah-salah", "newPassword": "kata-sandi-baru"}) // #nosec G101 -- password salah untuk pengujian
		expect(t, code, 401, "sandi lama salah")
		code, _, _ = citra.do("POST", "/api/v1/account/password", map[string]string{"currentPassword": pw, "newPassword": "kata-sandi-baru"}) // #nosec G101 -- password baru untuk pengujian
		expect(t, code, 204, "ganti sandi")
	})
	t.Run("handover_points/effects_admin_adds_and_toggles", func(t *testing.T) {
		code, _, _ := admin.do("POST", "/api/v1/admin/handover-points", map[string]string{"name": "", "communityId": "x"})
		expect(t, code, 400, "nama kosong")
		code, body, _ := admin.do("POST", "/api/v1/admin/handover-points", map[string]string{"name": "Taman", "description": "Dekat air mancur", "communityId": "kom1"})
		expect(t, code, 201, "tambah titik")
		id := str(get(body, "data", "id"))
		code, _, _ = admin.do("PATCH", "/api/v1/admin/handover-points/"+id, map[string]any{})
		expect(t, code, 400, "isActive wajib")
		code, _, _ = admin.do("PATCH", "/api/v1/admin/handover-points/"+id, map[string]bool{"isActive": false})
		expect(t, code, 204, "nonaktifkan")
	})
	t.Run("delete_account/requires_password_and_effects_removes_account", func(t *testing.T) {
		code, _, _ := citra.do("DELETE", "/api/v1/account", map[string]string{"password": "salah-salah"}) // #nosec G101 -- password salah untuk pengujian
		expect(t, code, 401, "sandi salah")
		code, _, _ = citra.do("DELETE", "/api/v1/account", map[string]string{"password": "kata-sandi-baru"}) // #nosec G101 -- password pengujian
		expect(t, code, 204, "hapus akun")
		code, _, _ = citra.do("GET", "/api/v1/auth/me", nil)
		expect(t, code, 401, "sesi setelah hapus akun")
	})
}

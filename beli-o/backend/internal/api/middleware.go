package api

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"belio/internal/concepts/authentication"
	"belio/internal/errs"
)

const cookieName = "belio_session"

type ctxKey int

const (
	keySession ctxKey = iota
	keyUser
	keyRole
)

func sessionOf(r *http.Request) string {
	s, _ := r.Context().Value(keySession).(string)
	return s
}

func userOf(r *http.Request) string {
	s, _ := r.Context().Value(keyUser).(string)
	return s
}

func roleOf(r *http.Request) authentication.Role {
	s, _ := r.Context().Value(keyRole).(authentication.Role)
	return s
}

func cookieToken(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

func (s *Server) setSession(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{ // #nosec G124 -- Secure dan SameSite mengikuti konfigurasi server
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   7 * 24 * 3600,
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
		SameSite: s.cfg.SameSite,
	})
}

func (s *Server) clearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{ // #nosec G124 -- Secure dan SameSite mengikuti konfigurasi server
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
		SameSite: s.cfg.SameSite,
	})
}

// securityHeaders: header keamanan standar untuk semua respons API.
func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("X-Frame-Options", "DENY")
		hd.Set("Referrer-Policy", "no-referrer")
		hd.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		hd.Set("Permissions-Policy", "geolocation=(), camera=(), microphone=()")
		hd.Set("Cache-Control", "no-store")
		if s.cfg.CookieSecure {
			hd.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

// cors: hanya FrontendOrigin yang diizinkan.
func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && origin == s.cfg.FrontendOrigin {
			hd := w.Header()
			hd.Set("Access-Control-Allow-Origin", origin)
			hd.Set("Access-Control-Allow-Credentials", "true")
			hd.Add("Vary", "Origin")
			if r.Method == http.MethodOptions {
				hd.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
				hd.Set("Access-Control-Allow-Headers", "Content-Type")
				hd.Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		} else if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func originOf(r *http.Request) string {
	if o := r.Header.Get("Origin"); o != "" {
		return o
	}
	ref := r.Header.Get("Referer")
	if ref == "" {
		return ""
	}
	u, err := url.Parse(ref)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "invalid"
	}
	return u.Scheme + "://" + u.Host
}

// csrf: pemeriksaan Origin untuk metode yang mengubah data. Browser selalu mengirim Origin;
// permintaan ber-cookie tanpa Origin ditolak. SameSite pada cookie adalah lapisan kedua.
func (s *Server) csrf(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		origin := originOf(r)
		_, cookieErr := r.Cookie(cookieName)
		bad := origin != "" && (s.cfg.FrontendOrigin == "" || origin != s.cfg.FrontendOrigin)
		if bad || (origin == "" && cookieErr == nil) {
			writeError(w, &apiError{Status: http.StatusForbidden, Code: "CSRF_REJECTED", Message: "Origin permintaan tidak diizinkan"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// auth: sesi wajib valid; roles kosong berarti semua peran boleh.
func (s *Server) auth(roles ...authentication.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := cookieToken(r)
			user, err := s.app.UserOf(token)
			if err != nil {
				writeError(w, errs.New(errs.Unauthenticated, "Sesi tidak valid atau kedaluwarsa"))
				return
			}
			role, err := s.app.C.Auth.GetRole(user)
			if err != nil {
				writeError(w, errs.New(errs.Unauthenticated, "Sesi tidak valid atau kedaluwarsa"))
				return
			}
			if len(roles) > 0 && !slices.Contains(roles, role) {
				writeError(w, errs.New(errs.Forbidden, "Peran tidak diizinkan untuk aksi ini"))
				return
			}
			ctx := context.WithValue(r.Context(), keySession, token)
			ctx = context.WithValue(ctx, keyUser, user)
			ctx = context.WithValue(ctx, keyRole, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// optionalSession meneruskan token cookie (bila ada) tanpa mewajibkan login.
func (s *Server) optionalSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := cookieToken(r)
		ctx := context.WithValue(r.Context(), keySession, token)
		if user, err := s.app.UserOf(token); err == nil {
			ctx = context.WithValue(ctx, keyUser, user)
			if role, err := s.app.C.Auth.GetRole(user); err == nil {
				ctx = context.WithValue(ctx, keyRole, role)
			}
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type slot struct {
	start time.Time
	n     int
}

// limiter: pembatas laju jendela tetap per kunci (IP).
type limiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	now    func() time.Time
	hits   map[string]*slot
}

func newLimiter(limit int, window time.Duration) *limiter {
	return &limiter{limit: limit, window: window, now: time.Now, hits: map[string]*slot{}}
}

// allow mengembalikan false dan sisa detik tunggu bila batas terlampaui.
func (l *limiter) allow(key string) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.hits) > 10000 {
		for k, sl := range l.hits {
			if now.Sub(sl.start) >= l.window {
				delete(l.hits, k)
			}
		}
	}
	sl := l.hits[key]
	if sl == nil || now.Sub(sl.start) >= l.window {
		l.hits[key] = &slot{start: now, n: 1}
		return true, 0
	}
	if sl.n >= l.limit {
		return false, int(l.window.Seconds()-now.Sub(sl.start).Seconds()) + 1
	}
	sl.n++
	return true, 0
}

func (s *Server) clientIP(r *http.Request) string {
	if s.cfg.TrustProxy {
		if xf := r.Header.Get("X-Forwarded-For"); xf != "" {
			first, _, _ := strings.Cut(xf, ",")
			return strings.TrimSpace(first)
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (s *Server) limit(l *limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if allowed, retry := l.allow(s.clientIP(r)); !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(retry))
				writeError(w, &apiError{Status: http.StatusTooManyRequests, Code: "RATE_LIMITED", Message: "Terlalu banyak permintaan, coba lagi nanti"})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

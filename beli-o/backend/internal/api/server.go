// Package api: lapisan HTTP tipis (C2). Handler memvalidasi input, memeriksa sesi dan peran
// lewat middleware, memanggil sync atau aksi concept, lalu memetakan hasilnya ke respons.
// Handler tidak memakai database secara langsung.
package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"belio/internal/concepts/authentication"
	"belio/internal/syncs"
)

type Server struct {
	app                  *syncs.App
	cfg                  Config
	general, authRL, wRL *limiter
}

func chiParam(r *http.Request, name string) string { return chi.URLParam(r, name) }

// New membangun router lengkap. Semua endpoint ada di bawah /api/v1; /healthz di luar prefiks.
func New(app *syncs.App, cfg Config) http.Handler {
	cfg.defaults()
	s := &Server{
		app: app, cfg: cfg,
		general: newLimiter(cfg.GeneralPerMinute, time.Minute),
		authRL:  newLimiter(cfg.AuthPerMinute, time.Minute),
		wRL:     newLimiter(cfg.WritePerMinute, time.Minute),
	}
	const (
		buyer  = authentication.Buyer
		seller = authentication.Seller
		admin  = authentication.Admin
	)
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer, s.securityHeaders, s.cors, middleware.Timeout(cfg.RequestTimeout), s.limit(s.general))
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { ok(w, map[string]string{"status": "ok"}) })

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(s.csrf)

		// Publik
		r.Get("/categories", h(s.categories))
		r.With(s.optionalSession).Get("/products", h(s.browse))
		r.With(s.optionalSession).Get("/products/{id}", h(s.getProduct))
		r.Get("/products/{id}/reviews", h(s.productReviews))

		// Autentikasi (dibatasi ketat)
		r.Group(func(r chi.Router) {
			r.Use(s.limit(s.authRL))
			r.Post("/auth/register", h(s.register))
			r.Post("/auth/verify", h(s.verify))
			r.Post("/auth/login", h(s.login))
		})

		// Semua pengguna yang login
		r.Group(func(r chi.Router) {
			r.Use(s.auth())
			r.Post("/auth/logout", h(s.logout))
			r.Get("/auth/me", h(s.me))
			r.Delete("/account", h(s.deleteAccount))
			r.Patch("/account/profile", h(s.updateProfile))
			r.Post("/account/password", h(s.changePassword))
			r.Get("/preferences", h(s.getPreferences))
			r.Patch("/preferences", h(s.setPreferences))
			r.Get("/orders", h(s.listOrders))
			r.Get("/orders/{id}", h(s.getOrder))
			r.Post("/orders/{id}/cancel", h(s.orderAction(s.app.CancelOrder)))
			r.Get("/notifications", h(s.notifications))
			r.Post("/notifications/read-all", h(s.readAllNotifications))
			r.Post("/notifications/{id}/read", h(s.readNotification))
			r.Get("/recommendations", h(s.recommendations))
		})

		// Foto KTP: penjual pemilik atau admin
		r.With(s.auth(seller, admin)).Get("/verifications/documents/{id}", h(s.verificationDocument))

		// Pembeli
		r.Group(func(r chi.Router) {
			r.Use(s.auth(buyer))
			r.Get("/cart", h(s.getCart))
			r.Post("/cart/items", h(s.addCartItem))
			r.Patch("/cart/items/{id}", h(s.updateCartItem))
			r.Delete("/cart/items/{id}", h(s.removeCartItem))
			r.Delete("/cart", h(s.clearCart))
			r.Post("/orders/quote", h(s.quote))
			r.With(s.limit(s.wRL)).Post("/orders", h(s.placeOrder))
			r.Post("/orders/{id}/received", h(s.orderAction(s.app.MarkOrderReceived)))
			r.Post("/orders/{id}/report-payment", h(s.orderAction(s.app.ReportPayment)))
			r.Get("/handover-points", h(s.handoverPoints))
			r.Post("/reviews", h(s.addReview))
		})

		// Penjual
		r.Group(func(r chi.Router) {
			r.Use(s.auth(seller))
			r.Post("/products", h(s.createProduct))
			r.Patch("/products/{id}", h(s.updateProduct))
			r.Post("/products/{id}/archive", h(s.archiveProduct))
			r.Post("/products/{id}/unarchive", h(s.unarchiveProduct))
			r.Get("/seller/products", h(s.sellerProducts))
			r.Get("/seller/stats", h(s.sellerStats))
			r.Get("/seller/reviews", h(s.sellerReviews))
			r.Post("/seller/reviews/{id}/reply", h(s.replyToReview))
			r.Post("/orders/{id}/accept", h(s.orderAction(s.app.AcceptOrder)))
			r.Post("/orders/{id}/ready", h(s.orderAction(s.app.MarkOrderReady)))
			r.Post("/orders/{id}/confirm-payment", h(s.orderAction(s.app.ConfirmPayment)))
			r.Post("/promotions", h(s.applyPromotion))
			r.Delete("/promotions/{id}", h(s.cancelPromotion))
			r.Get("/seller/promotions", h(s.sellerPromotions))
			r.Get("/seller/verification", h(s.verificationStatus))
			r.With(s.limit(s.wRL)).Post("/seller/verification", h(s.submitVerification))
		})

		// Admin
		r.Group(func(r chi.Router) {
			r.Use(s.auth(admin))
			r.Post("/admin/products/{id}/takedown", h(s.takeDown))
			r.Post("/admin/handover-points", h(s.addHandoverPoint))
			r.Patch("/admin/handover-points/{id}", h(s.setHandoverPointActive))
			r.Delete("/admin/reviews/{id}", h(s.removeReview))
			r.Get("/admin/promotion-settings", h(s.getPromotionSettings))
			r.Patch("/admin/promotion-settings", h(s.setPromotionSettings))
			r.Get("/admin/verifications", h(s.listVerifications))
			r.Post("/admin/verifications/{id}/approve", h(s.approveVerification))
			r.Post("/admin/verifications/{id}/reject", h(s.rejectVerification))
			r.Get("/admin/summary", h(s.adminSummary))
		})
	})
	return r
}

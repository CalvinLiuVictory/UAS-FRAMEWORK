// Package syncs adalah satu-satunya tempat concept digabungkan (C2). Setiap sync adalah satu
// fungsi; sync berpola "when Concept.action" (cascade) dipanggil di dalam fungsi pemicunya.
package syncs

import (
	"database/sql"
	"time"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/cart"
	"belio/internal/concepts/community"
	"belio/internal/concepts/notification"
	"belio/internal/concepts/order"
	"belio/internal/concepts/product"
	"belio/internal/concepts/promotion"
	"belio/internal/concepts/review"
	"belio/internal/concepts/sellerverification"
	"belio/internal/errs"
)

type Concepts struct {
	// DB diisi bila Order, Product, dan Cart memakai PostgreSQL yang sama, agar checkout
	// dan pembatalan berjalan dalam satu transaksi. nil = penyimpanan memori.
	DB *sql.DB

	Auth         *authentication.Store
	Cart         *cart.Cart
	Community    *community.Store
	Notification *notification.Store
	Order        *order.Order
	Product      *product.Product
	Promotion    *promotion.Store
	Review       *review.Store
	Verification *sellerverification.Store
}

// NewConcepts merangkai semua concept (penyimpanan memori) dengan jam yang sama.
func NewConcepts(now func() time.Time) *Concepts {
	return &Concepts{
		Auth:         authentication.New(authentication.Options{Now: now}),
		Cart:         cart.New(now),
		Community:    community.New(now),
		Notification: notification.New(now),
		Order:        order.New(now),
		Product:      product.New(now),
		Promotion:    promotion.New(promotion.Options{Now: now}),
		Review:       review.New(now),
		Verification: sellerverification.New(now),
	}
}

type App struct{ C *Concepts }

func New(c *Concepts) *App { return &App{C: c} }

// UserOf mengubah token sesi menjadi ID pengguna (UNAUTHENTICATED bila tidak valid).
func (a *App) UserOf(session string) (string, error) { return a.C.Auth.GetUser(session) }

// AsRole seperti UserOf, tetapi pengguna harus berperan role (FORBIDDEN bila tidak).
func (a *App) AsRole(session string, role authentication.Role) (string, error) {
	user, err := a.UserOf(session)
	if err != nil {
		return "", err
	}
	got, err := a.C.Auth.GetRole(user)
	if err != nil {
		return "", err
	}
	if got != role {
		return "", errs.New(errs.Forbidden, "Hanya "+string(role))
	}
	return user, nil
}

// cartGroups: requires keranjang tidak kosong dan semua produk ACTIVE.
func (a *App) cartGroups(user string) ([]cart.Line, []sellerGroup, error) {
	lines, err := a.C.Cart.Summary(user)
	if err != nil && errs.CodeOf(err) != errs.NotFound {
		return nil, nil, err
	}
	if len(lines) == 0 {
		return nil, nil, errs.New(errs.Invalid, "Keranjang kosong")
	}
	ids := make([]string, len(lines))
	for i, l := range lines {
		ids[i] = l.Item
	}
	products := a.C.Product.GetMany(ids)
	if len(products) != len(lines) {
		return nil, nil, errs.New(errs.Conflict, "Ada produk yang tidak tersedia")
	}
	for _, p := range products {
		if p.Status != product.Active {
			return nil, nil, errs.New(errs.Conflict, "Ada produk yang tidak tersedia")
		}
	}
	return lines, groupBySeller(lines, products), nil
}

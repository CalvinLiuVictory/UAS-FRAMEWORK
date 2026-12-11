package syncs

import (
	"time"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/product"
	"belio/internal/errs"
)

// AddToCart (S6, S7): hanya BUYER. requires produk ACTIVE dan stok cukup.
func (a *App) AddToCart(session, item string, quantity int) error {
	user, err := a.AsRole(session, authentication.Buyer)
	if err != nil {
		return err
	}
	p, err := a.C.Product.Get(item)
	if err != nil {
		return err
	}
	if p.Status != product.Active || p.Stock < quantity {
		return errs.New(errs.Conflict, "Produk tidak tersedia atau stok kurang")
	}
	return a.C.Cart.AddItem(user, item, quantity)
}

// AddReview (S14): requires barang pesanan sudah diterima pembeli.
func (a *App) AddReview(session, orderItemID, productID string, rating int, comment string) (string, error) {
	user, err := a.UserOf(session)
	if err != nil {
		return "", err
	}
	ok, err := a.C.Order.IsItemReceived(orderItemID, user)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", errs.New(errs.Forbidden, "Barang belum diterima")
	}
	return a.C.Review.Add(user, orderItemID, productID, rating, comment)
}

type SellerReview struct {
	ID           string
	ProductID    string
	ProductTitle string
	Rating       int
	Comment      string
	Reply        string
	RepliedAt    *time.Time
	CreatedAt    time.Time
}

// SellerReviews (S31): penjual melihat ulasan produknya.
func (a *App) SellerReviews(session string) ([]SellerReview, error) {
	user, err := a.AsRole(session, authentication.Seller)
	if err != nil {
		return nil, err
	}
	products := a.C.Product.ListBySeller(user, "")
	title := map[string]string{}
	ids := make([]string, len(products))
	for i, p := range products {
		title[p.ID], ids[i] = p.Title, p.ID
	}
	out := []SellerReview{}
	for _, r := range a.C.Review.ListByProducts(ids) {
		out = append(out, SellerReview{ID: r.ID, ProductID: r.Product, ProductTitle: title[r.Product], Rating: r.Rating, Comment: r.Comment, Reply: r.Reply, RepliedAt: r.RepliedAt, CreatedAt: r.CreatedAt})
	}
	return out, nil
}

// ReplyToReview (S32): penjual hanya boleh membalas ulasan produk miliknya.
func (a *App) ReplyToReview(session, reviewID, text string) error {
	user, err := a.AsRole(session, authentication.Seller)
	if err != nil {
		return err
	}
	r, err := a.C.Review.Get(reviewID)
	if err != nil {
		return err
	}
	p, err := a.C.Product.Get(r.Product)
	if err != nil {
		return err
	}
	if p.Seller != user {
		return errs.New(errs.Forbidden, "Bukan ulasan untuk produk milik penjual")
	}
	return a.C.Review.Reply(reviewID, text)
}

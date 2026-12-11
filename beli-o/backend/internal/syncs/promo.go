package syncs

import (
	"belio/internal/concepts/authentication"
	"belio/internal/concepts/order"
	"belio/internal/concepts/product"
	"belio/internal/errs"
)

// ApplyPromotion (S16): produk harus milik penjual dan ACTIVE; penjual kecil mendapat kuota khusus.
func (a *App) ApplyPromotion(session, productID string, durationDays int) (string, error) {
	user, err := a.AsRole(session, authentication.Seller)
	if err != nil {
		return "", err
	}
	p, err := a.C.Product.Get(productID)
	if err != nil {
		return "", err
	}
	if p.Seller != user || p.Status != product.Active {
		return "", errs.New(errs.Forbidden, "Produk harus milik sendiri dan aktif")
	}
	completed := 0
	for _, o := range a.C.Order.List(user) {
		if o.Seller == user && o.Status == order.Received {
			completed++
		}
	}
	return a.C.Promotion.Apply(user, productID, durationDays, IsSmallSeller(completed))
}

// SetSmallSellerShare (S21): hanya ADMIN.
func (a *App) SetSmallSellerShare(session string, percent int) error {
	if _, err := a.AsRole(session, authentication.Admin); err != nil {
		return err
	}
	return a.C.Promotion.SetSmallSellerShare(percent)
}

// SetTotalSlots: hanya ADMIN.
func (a *App) SetTotalSlots(session string, slots int) error {
	if _, err := a.AsRole(session, authentication.Admin); err != nil {
		return err
	}
	return a.C.Promotion.SetTotalSlots(slots)
}

// GetRecommendations (S22): tanpa persetujuan personalisasi, hasilnya kosong.
func (a *App) GetRecommendations(session string) ([]product.Row, error) {
	user, err := a.UserOf(session)
	if err != nil {
		return nil, err
	}
	prefs, err := a.C.Promotion.GetPreferences(user)
	if err != nil {
		return nil, err
	}
	if !prefs.PersonalizationEnabled {
		return []product.Row{}, nil
	}
	var history []HistoryItem
	var ids []string
	for _, o := range a.C.Order.List(user) {
		if o.Buyer != user {
			continue
		}
		d, err := a.C.Order.Get(o.ID)
		if err != nil {
			return nil, err
		}
		for _, it := range d.Items {
			history = append(history, HistoryItem{Item: it.Item, Quantity: it.Quantity})
			ids = append(ids, it.Item)
		}
	}
	category := MostBoughtCategory(history, a.C.Product.GetMany(ids))
	if category == "" {
		return []product.Row{}, nil
	}
	return a.C.Product.ListSearchFilter(product.SearchArgs{CategoryID: category, Page: 1, PageSize: 6})
}

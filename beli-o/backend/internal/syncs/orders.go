package syncs

import (
	"math"
	"time"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/notification"
	"belio/internal/concepts/order"
	"belio/internal/concepts/product"
	"belio/internal/errs"
)

type SellerQuote struct {
	Seller string
	order.Totals
}

// GetQuote (S8): rincian biaya per penjual untuk isi keranjang.
func (a *App) GetQuote(session string, ht order.HandoverType) ([]SellerQuote, error) {
	user, err := a.UserOf(session)
	if err != nil {
		return nil, err
	}
	_, groups, err := a.cartGroups(user)
	if err != nil {
		return nil, err
	}
	out := make([]SellerQuote, 0, len(groups))
	for _, g := range groups {
		t, err := a.C.Order.Quote(g.Lines, ServiceFeeIDR, FeeFor(ht))
		if err != nil {
			return nil, err
		}
		out = append(out, SellerQuote{Seller: g.Seller, Totals: t})
	}
	return out, nil
}

// ListMeetingPoints (S9): titik temu semua komunitas pengguna.
func (a *App) ListMeetingPoints(session string) ([]order.HandoverPoint, error) {
	user, err := a.UserOf(session)
	if err != nil {
		return nil, err
	}
	out := []order.HandoverPoint{}
	for _, c := range a.C.Community.CommunityOf(user) {
		out = append(out, a.C.Order.ListHandoverPoints(c.ID)...)
	}
	return out, nil
}

type PlaceArgs struct {
	Session         string
	HandoverType    order.HandoverType
	HandoverPointID string
	Address         string
	Note            string
	PaymentMethod   order.PaymentMethod
}

// PlaceOrder (S10, dengan cascade S11, S12, S33): satu pesanan per penjual. requires stok cukup.
// effects: stok berkurang, barang dikeluarkan dari keranjang, penjual diberi notifikasi.
func (a *App) PlaceOrder(args PlaceArgs) ([]string, error) {
	user, err := a.UserOf(args.Session)
	if err != nil {
		return nil, err
	}
	lines, groups, err := a.cartGroups(user)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(lines))
	for i, l := range lines {
		ids[i] = l.Item
	}
	stock := map[string]int{}
	for _, p := range a.C.Product.GetMany(ids) {
		stock[p.ID] = p.Stock
	}
	for _, l := range lines {
		if stock[l.Item] < l.Quantity {
			return nil, errs.New(errs.Conflict, "Stok tidak cukup")
		}
	}
	if a.C.DB != nil {
		return a.placeOrderTx(user, args, groups)
	}
	placed := []string{}
	for _, g := range groups {
		oid, err := a.C.Order.Place(user, g.Seller, g.Lines, args.HandoverType, args.HandoverPointID, args.Address, args.Note, args.PaymentMethod, ServiceFeeIDR, FeeFor(args.HandoverType))
		if err != nil {
			return placed, err
		}
		placed = append(placed, oid)
		for _, l := range g.Lines {
			if err := a.C.Product.ReduceStock(l.Item, l.Quantity); err != nil {
				return placed, err
			}
		}
		removed := make([]string, len(g.Lines))
		for i, l := range g.Lines {
			removed[i] = l.Item
		}
		if err := a.C.Cart.RemoveItems(user, removed); err != nil {
			return placed, err
		}
		if _, err := a.C.Notification.Notify(g.Seller, notification.OrderPlaced, oid); err != nil {
			return placed, err
		}
	}
	return placed, nil
}

func toBuyer(d order.Detail) string  { return d.Buyer }
func toSeller(d order.Detail) string { return d.Seller }

func (a *App) notifyOrder(orderID string, kind notification.Kind, target func(order.Detail) string) error {
	d, err := a.C.Order.Get(orderID)
	if err != nil {
		return err
	}
	_, err = a.C.Notification.Notify(target(d), kind, orderID)
	return err
}

// AcceptOrder (S34): penjual menerima; pembeli diberi notifikasi.
func (a *App) AcceptOrder(session, orderID string) error {
	user, err := a.UserOf(session)
	if err != nil {
		return err
	}
	if err := a.C.Order.Accept(orderID, user); err != nil {
		return err
	}
	return a.notifyOrder(orderID, notification.OrderAccepted, toBuyer)
}

// MarkOrderReady (S34): penjual menandai siap; pembeli diberi notifikasi.
func (a *App) MarkOrderReady(session, orderID string) error {
	user, err := a.UserOf(session)
	if err != nil {
		return err
	}
	if err := a.C.Order.MarkReady(orderID, user); err != nil {
		return err
	}
	return a.notifyOrder(orderID, notification.OrderReady, toBuyer)
}

// MarkOrderReceived (S34): pembeli menandai diterima; penjual diberi notifikasi.
func (a *App) MarkOrderReceived(session, orderID string) error {
	user, err := a.UserOf(session)
	if err != nil {
		return err
	}
	if err := a.C.Order.MarkReceived(orderID, user); err != nil {
		return err
	}
	return a.notifyOrder(orderID, notification.OrderReceived, toSeller)
}

// ReportPayment (S35): pembeli melapor bayar; penjual diberi notifikasi.
func (a *App) ReportPayment(session, orderID string) error {
	user, err := a.UserOf(session)
	if err != nil {
		return err
	}
	if err := a.C.Order.ReportPayment(orderID, user); err != nil {
		return err
	}
	return a.notifyOrder(orderID, notification.PaymentReported, toSeller)
}

// ConfirmPayment (S36): penjual mengonfirmasi; pembeli diberi notifikasi.
func (a *App) ConfirmPayment(session, orderID string) error {
	user, err := a.UserOf(session)
	if err != nil {
		return err
	}
	if err := a.C.Order.ConfirmPayment(orderID, user); err != nil {
		return err
	}
	return a.notifyOrder(orderID, notification.PaymentConfirmed, toBuyer)
}

// CancelOrder (S13 dan S34): stok dikembalikan; pihak lawan diberi notifikasi.
func (a *App) CancelOrder(session, orderID string) error {
	user, err := a.UserOf(session)
	if err != nil {
		return err
	}
	if a.C.DB != nil {
		err = a.cancelOrderTx(orderID, user)
	} else {
		err = a.cancelOrderMemory(orderID, user)
	}
	if err != nil {
		return err
	}
	d, err := a.C.Order.Get(orderID)
	if err != nil {
		return err
	}
	other := d.Buyer
	if d.Buyer == user {
		other = d.Seller
	}
	_, err = a.C.Notification.Notify(other, notification.OrderCancelled, orderID)
	return err
}

type RatingAgg struct {
	Avg   float64
	Count int
}

type ProductStat struct {
	ID       string
	Title    string
	Status   product.Status
	Stock    int
	PriceIDR int
	Rating   RatingAgg
}

type SellerStats struct {
	order.SellerReport
	Rating   RatingAgg
	Products []ProductStat
}

// SellerStats (S30): pendapatan dan rating produk penjual.
func (a *App) SellerStats(session string) (SellerStats, error) {
	user, err := a.AsRole(session, authentication.Seller)
	if err != nil {
		return SellerStats{}, err
	}
	products := a.C.Product.ListBySeller(user, "")
	ids := make([]string, len(products))
	for i, p := range products {
		ids[i] = p.ID
	}
	ratings := a.C.Review.RatingSummary(ids)
	total, weighted := 0, 0.0
	for _, r := range ratings {
		total += r.Count
		weighted += r.Avg * float64(r.Count)
	}
	out := SellerStats{SellerReport: a.C.Order.SellerSummary(user), Products: []ProductStat{}}
	if total > 0 {
		out.Rating = RatingAgg{Avg: math.Round(weighted/float64(total)*10) / 10, Count: total}
	}
	for _, p := range products {
		r := ratings[p.ID]
		out.Products = append(out.Products, ProductStat{ID: p.ID, Title: p.Title, Status: p.Status, Stock: p.Stock, PriceIDR: p.PriceIDR, Rating: RatingAgg{Avg: r.Avg, Count: r.Count}})
	}
	return out, nil
}

// OrderSummary (S29): hanya ADMIN.
func (a *App) OrderSummary(session string, from, to time.Time) (order.Report, error) {
	if _, err := a.AsRole(session, authentication.Admin); err != nil {
		return order.Report{}, err
	}
	return a.C.Order.Summary(from, to)
}

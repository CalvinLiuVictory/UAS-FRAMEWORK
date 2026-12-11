package syncs

import (
	"testing"
	"time"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/cart"
	"belio/internal/concepts/notification"
	"belio/internal/concepts/order"
	"belio/internal/concepts/product"
	"belio/internal/concepts/sellerverification"
	"belio/internal/errs"
)

const pw = "rahasia123"

type acct struct{ id, session string }

type world struct {
	t                              *testing.T
	app                            *App
	comm, cat, point               string
	buyer, seller, outsider, admin acct
	lamp, other                    string
}

func want(t *testing.T, err error, code errs.Code) {
	t.Helper()
	if errs.CodeOf(err) != code {
		t.Fatalf("galat = %v, ingin kode %q", err, code)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("galat tak terduga: %v", err)
	}
}

func (w *world) signup(name, email string, role authentication.Role) acct {
	w.t.Helper()
	reg, err := w.app.Register(name, email, pw, role)
	must(w.t, err)
	must(w.t, w.app.VerifyEmail(reg.VerificationToken))
	s, err := w.app.C.Auth.Login(email, pw)
	must(w.t, err)
	return acct{id: reg.User, session: s}
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{t: t, app: New(NewConcepts(nil))}
	c := w.app.C
	var err error
	w.comm, err = c.Community.Create("Kampus A", "Jakarta")
	must(t, err)
	must(t, c.Community.AddDomain(w.comm, "kampus.ac.id"))
	w.point, err = c.Order.AddHandoverPoint("Gerbang", "", w.comm)
	must(t, err)
	w.cat = c.Product.AddCategory("Elektronik")
	w.buyer = w.signup("Bima", "bima@kampus.ac.id", authentication.Buyer)
	w.seller = w.signup("Sari", "sari@kampus.ac.id", authentication.Seller)
	w.outsider = w.signup("Out", "out@gmail.com", authentication.Seller)
	adminID := c.Auth.CreateAdmin("Admin", "admin@x.id", pw)
	s, err := c.Auth.Login("admin@x.id", pw)
	must(t, err)
	w.admin = acct{id: adminID, session: s}
	w.lamp, err = c.Product.Create(w.seller.id, product.Input{Title: "Lampu", PriceIDR: 50000, Stock: 5, CategoryIDs: []string{w.cat}})
	must(t, err)
	w.other, err = c.Product.Create(w.outsider.id, product.Input{Title: "Kipas", PriceIDR: 30000, Stock: 5})
	must(t, err)
	return w
}

func (w *world) place(items map[string]int) []string {
	w.t.Helper()
	for item, q := range items {
		must(w.t, w.app.AddToCart(w.buyer.session, item, q))
	}
	ids, err := w.app.PlaceOrder(PlaceArgs{Session: w.buyer.session, HandoverType: order.MeetingPoint, HandoverPointID: w.point, PaymentMethod: order.COD})
	must(w.t, err)
	return ids
}

func (w *world) has(user string, k notification.Kind) bool {
	for _, n := range w.app.C.Notification.List(user, 50) {
		if n.Kind == k {
			return true
		}
	}
	return false
}

func (w *world) stock(productID string) int {
	p, err := w.app.C.Product.Get(productID)
	must(w.t, err)
	return p.Stock
}

func TestPure(t *testing.T) {
	t.Run("DomainOf/lowercases_and_handles_missing_at", func(t *testing.T) {
		if DomainOf("A@Kampus.AC.ID") != "kampus.ac.id" || DomainOf("tanpa-at") != "" {
			t.Fatal("DomainOf salah")
		}
	})
	t.Run("FeeFor/meeting_point_free_address_paid", func(t *testing.T) {
		if FeeFor(order.MeetingPoint) != 0 || FeeFor(order.Address) != AddressFeeIDR {
			t.Fatal("FeeFor salah")
		}
	})
	t.Run("IsSmallSeller/threshold", func(t *testing.T) {
		if !IsSmallSeller(SmallSellerMaxOrders-1) || IsSmallSeller(SmallSellerMaxOrders) {
			t.Fatal("IsSmallSeller salah")
		}
	})
	t.Run("MostBoughtCategory/weights_quantity_and_breaks_ties_by_smallest_id", func(t *testing.T) {
		ps := []product.Row{{ID: "p1", CategoryIDs: []string{"b", "a"}}, {ID: "p2", CategoryIDs: []string{"c"}}}
		if got := MostBoughtCategory([]HistoryItem{{"p1", 1}, {"p2", 1}}, ps); got != "a" {
			t.Fatalf("seri = %q, ingin a", got)
		}
		if got := MostBoughtCategory([]HistoryItem{{"p1", 1}, {"p2", 5}}, ps); got != "c" {
			t.Fatalf("bobot = %q, ingin c", got)
		}
		if got := MostBoughtCategory(nil, ps); got != "" {
			t.Fatalf("kosong = %q", got)
		}
	})
	t.Run("groupBySeller/one_group_per_seller_skipping_unknown", func(t *testing.T) {
		ps := []product.Row{{ID: "p1", Seller: "s1", Title: "A", PriceIDR: 10}, {ID: "p2", Seller: "s2", Title: "B", PriceIDR: 20}, {ID: "p3", Seller: "s1", Title: "C", PriceIDR: 30}}
		lines := cartLines("p1", "p2", "p3", "zz")
		g := groupBySeller(lines, ps)
		if len(g) != 2 || g[0].Seller != "s1" || len(g[0].Lines) != 2 || g[0].Lines[1].TitleSnapshot != "C" {
			t.Fatalf("kelompok = %+v", g)
		}
	})
}

func TestRegisterAndVerify(t *testing.T) {
	w := newWorld(t)
	c := w.app.C
	t.Run("Register/effects_initializes_preferences_off", func(t *testing.T) {
		p, err := c.Promotion.GetPreferences(w.buyer.id)
		must(t, err)
		if p.PersonalizationEnabled {
			t.Fatal("personalisasi harus mati secara bawaan")
		}
	})
	t.Run("Register/requires_valid_registration", func(t *testing.T) {
		_, err := w.app.Register("X", "bukan-email", pw, authentication.Buyer)
		want(t, err, errs.Invalid)
	})
	t.Run("VerifyEmail/effects_joins_community_only_for_matching_domain", func(t *testing.T) {
		if len(c.Community.CommunityOf(w.buyer.id)) != 1 {
			t.Fatal("pembeli kampus harus masuk komunitas")
		}
		if len(c.Community.CommunityOf(w.outsider.id)) != 0 {
			t.Fatal("email gmail tidak boleh masuk komunitas")
		}
	})
	t.Run("VerifyEmail/requires_valid_token", func(t *testing.T) {
		want(t, w.app.VerifyEmail("salah"), errs.Invalid)
	})
}

func TestAuthHelpers(t *testing.T) {
	w := newWorld(t)
	t.Run("UserOf/requires_valid_session", func(t *testing.T) {
		_, err := w.app.UserOf("zz")
		want(t, err, errs.Unauthenticated)
	})
	t.Run("AsRole/requires_matching_role", func(t *testing.T) {
		_, err := w.app.AsRole(w.buyer.session, authentication.Seller)
		want(t, err, errs.Forbidden)
		_, err = w.app.AsRole("zz", authentication.Seller)
		want(t, err, errs.Unauthenticated)
		u, err := w.app.AsRole(w.seller.session, authentication.Seller)
		must(t, err)
		if u != w.seller.id {
			t.Fatal("ID pengguna salah")
		}
	})
}

func TestBrowseCatalog(t *testing.T) {
	w := newWorld(t)
	base := BrowseArgs{Page: 1, PageSize: 10}
	t.Run("effects_guest_sees_all_active_products", func(t *testing.T) {
		r, err := w.app.BrowseCatalog(base)
		must(t, err)
		if len(r.Products) != 2 {
			t.Fatalf("produk = %d", len(r.Products))
		}
	})
	t.Run("requires_login_for_community_filter", func(t *testing.T) {
		a := base
		a.CommunityOnly = true
		_, err := w.app.BrowseCatalog(a)
		want(t, err, errs.Unauthenticated)
		a.Session = "zz"
		_, err = w.app.BrowseCatalog(a)
		want(t, err, errs.Unauthenticated)
	})
	t.Run("effects_community_filter_shows_fellow_sellers_only", func(t *testing.T) {
		a := base
		a.Session, a.CommunityOnly = w.buyer.session, true
		r, err := w.app.BrowseCatalog(a)
		must(t, err)
		if len(r.Products) != 1 || r.Products[0].ID != w.lamp {
			t.Fatalf("produk = %+v", r.Products)
		}
	})
	t.Run("effects_verified_filter_empty_until_approved", func(t *testing.T) {
		a := base
		a.VerifiedOnly = true
		r, _ := w.app.BrowseCatalog(a)
		if len(r.Products) != 0 {
			t.Fatalf("produk = %+v", r.Products)
		}
		id, err := w.app.C.Verification.Submit(w.seller.id, "http://bukti")
		must(t, err)
		must(t, w.app.ApproveVerification(w.admin.session, id))
		r, _ = w.app.BrowseCatalog(a)
		if len(r.Products) != 1 || r.Products[0].ID != w.lamp {
			t.Fatalf("produk = %+v", r.Products)
		}
		a.Session, a.CommunityOnly = w.buyer.session, true
		r, _ = w.app.BrowseCatalog(a)
		if len(r.Products) != 1 {
			t.Fatalf("gabungan = %+v", r.Products)
		}
		a.Session = w.outsider.session // bukan anggota komunitas mana pun: hanya dirinya
		r, _ = w.app.BrowseCatalog(a)
		if len(r.Products) != 0 {
			t.Fatalf("gabungan outsider = %+v", r.Products)
		}
	})
	t.Run("effects_marks_promoted_products", func(t *testing.T) {
		_, err := w.app.ApplyPromotion(w.seller.session, w.lamp, 3)
		must(t, err)
		r, _ := w.app.BrowseCatalog(base)
		if len(r.PromotedIDs) != 1 || r.PromotedIDs[0] != w.lamp {
			t.Fatalf("promosi = %v", r.PromotedIDs)
		}
	})
	t.Run("requires_valid_paging", func(t *testing.T) {
		a := base
		a.Page = 0
		_, err := w.app.BrowseCatalog(a)
		want(t, err, errs.Invalid)
	})
}

func TestProductSyncs(t *testing.T) {
	w := newWorld(t)
	in := product.Input{Title: "Baru", PriceIDR: 1000, Stock: 1}
	t.Run("CreateProduct/requires_seller_role", func(t *testing.T) {
		_, err := w.app.CreateProduct(w.buyer.session, in)
		want(t, err, errs.Forbidden)
	})
	t.Run("CreateProduct/effects_creates_for_seller", func(t *testing.T) {
		id, err := w.app.CreateProduct(w.seller.session, in)
		must(t, err)
		p, _ := w.app.C.Product.Get(id)
		if p.Seller != w.seller.id {
			t.Fatal("penjual produk salah")
		}
	})
	t.Run("UpdateProduct/requires_seller_role_and_ownership", func(t *testing.T) {
		want(t, w.app.UpdateProduct(w.buyer.session, w.lamp, in), errs.Forbidden)
		want(t, w.app.UpdateProduct(w.outsider.session, w.lamp, in), errs.Forbidden)
		must(t, w.app.UpdateProduct(w.seller.session, w.lamp, in))
	})
	t.Run("Archive_Unarchive/requires_seller_role", func(t *testing.T) {
		want(t, w.app.ArchiveProduct(w.buyer.session, w.lamp), errs.Forbidden)
		want(t, w.app.UnarchiveProduct(w.buyer.session, w.lamp), errs.Forbidden)
		must(t, w.app.ArchiveProduct(w.seller.session, w.lamp))
		must(t, w.app.UnarchiveProduct(w.seller.session, w.lamp))
	})
	t.Run("TakeDownProduct/requires_admin_role", func(t *testing.T) {
		want(t, w.app.TakeDownProduct(w.seller.session, w.lamp, "x"), errs.Forbidden)
	})
	t.Run("TakeDownProduct/effects_ends_promotions_S20", func(t *testing.T) {
		_, err := w.app.ApplyPromotion(w.seller.session, w.lamp, 3)
		must(t, err)
		must(t, w.app.TakeDownProduct(w.admin.session, w.lamp, "melanggar"))
		if w.app.C.Promotion.IsPromoted(w.lamp) {
			t.Fatal("promosi harus berakhir")
		}
	})
	t.Run("TakeDownProduct/requires_reason", func(t *testing.T) {
		want(t, w.app.TakeDownProduct(w.admin.session, w.other, " "), errs.Invalid)
	})
}

func TestQuoteAndMeetingPoints(t *testing.T) {
	w := newWorld(t)
	t.Run("GetQuote/requires_non_empty_cart", func(t *testing.T) {
		_, err := w.app.GetQuote(w.buyer.session, order.MeetingPoint)
		want(t, err, errs.Invalid)
	})
	must(t, w.app.AddToCart(w.buyer.session, w.lamp, 2))
	t.Run("GetQuote/effects_totals_per_seller", func(t *testing.T) {
		q, err := w.app.GetQuote(w.buyer.session, order.MeetingPoint)
		must(t, err)
		if len(q) != 1 || q[0].Seller != w.seller.id || q[0].TotalIDR != 100000+ServiceFeeIDR {
			t.Fatalf("kutipan = %+v", q)
		}
		q, _ = w.app.GetQuote(w.buyer.session, order.Address)
		if q[0].TotalIDR != 100000+ServiceFeeIDR+AddressFeeIDR {
			t.Fatalf("kutipan alamat = %+v", q)
		}
	})
	t.Run("GetQuote/requires_login", func(t *testing.T) {
		_, err := w.app.GetQuote("zz", order.MeetingPoint)
		want(t, err, errs.Unauthenticated)
	})
	t.Run("ListMeetingPoints/effects_points_of_users_communities", func(t *testing.T) {
		pts, err := w.app.ListMeetingPoints(w.buyer.session)
		must(t, err)
		if len(pts) != 1 || pts[0].ID != w.point {
			t.Fatalf("titik temu = %+v", pts)
		}
		pts, _ = w.app.ListMeetingPoints(w.outsider.session)
		if len(pts) != 0 {
			t.Fatalf("outsider = %+v", pts)
		}
		_, err = w.app.ListMeetingPoints("zz")
		want(t, err, errs.Unauthenticated)
	})
}

func TestPlaceOrder(t *testing.T) {
	w := newWorld(t)
	args := PlaceArgs{Session: w.buyer.session, HandoverType: order.MeetingPoint, HandoverPointID: w.point, PaymentMethod: order.COD}
	t.Run("requires_login", func(t *testing.T) {
		a := args
		a.Session = "zz"
		_, err := w.app.PlaceOrder(a)
		want(t, err, errs.Unauthenticated)
	})
	t.Run("requires_non_empty_cart", func(t *testing.T) {
		_, err := w.app.PlaceOrder(args)
		want(t, err, errs.Invalid)
	})
	must(t, w.app.AddToCart(w.buyer.session, w.lamp, 3))
	t.Run("requires_stock_sufficient", func(t *testing.T) {
		must(t, w.app.C.Product.ReduceStock(w.lamp, 4)) // stok tinggal 1
		_, err := w.app.PlaceOrder(args)
		want(t, err, errs.Conflict)
		must(t, w.app.C.Product.RestoreStock(w.lamp, 4))
	})
	t.Run("requires_all_products_active", func(t *testing.T) {
		must(t, w.app.ArchiveProduct(w.seller.session, w.lamp))
		_, err := w.app.PlaceOrder(args)
		want(t, err, errs.Conflict)
		must(t, w.app.UnarchiveProduct(w.seller.session, w.lamp))
	})
	t.Run("requires_valid_handover", func(t *testing.T) {
		a := args
		a.HandoverPointID = "zz"
		_, err := w.app.PlaceOrder(a)
		want(t, err, errs.Invalid)
	})
	must(t, w.app.AddToCart(w.buyer.session, w.other, 1))
	t.Run("effects_creates_order_per_seller_S10", func(t *testing.T) {
		ids, err := w.app.PlaceOrder(args)
		must(t, err)
		if len(ids) != 2 {
			t.Fatalf("pesanan = %v", ids)
		}
	})
	t.Run("effects_reduces_stock_S11", func(t *testing.T) {
		if w.stock(w.lamp) != 2 || w.stock(w.other) != 4 {
			t.Fatalf("stok = %d, %d", w.stock(w.lamp), w.stock(w.other))
		}
	})
	t.Run("effects_empties_cart_S12", func(t *testing.T) {
		lines, _ := w.app.C.Cart.Summary(w.buyer.id)
		if len(lines) != 0 {
			t.Fatalf("keranjang = %+v", lines)
		}
	})
	t.Run("effects_notifies_each_seller_S33", func(t *testing.T) {
		if !w.has(w.seller.id, notification.OrderPlaced) || !w.has(w.outsider.id, notification.OrderPlaced) {
			t.Fatal("penjual belum diberi notifikasi")
		}
	})
}

func TestOrderProgress(t *testing.T) {
	w := newWorld(t)
	oid := w.place(map[string]int{w.lamp: 2})[0]
	t.Run("AcceptOrder/requires_seller_of_order", func(t *testing.T) {
		want(t, w.app.AcceptOrder(w.buyer.session, oid), errs.Conflict)
		want(t, w.app.AcceptOrder("zz", oid), errs.Unauthenticated)
	})
	t.Run("AcceptOrder/effects_notifies_buyer_S34", func(t *testing.T) {
		must(t, w.app.AcceptOrder(w.seller.session, oid))
		if !w.has(w.buyer.id, notification.OrderAccepted) {
			t.Fatal("pembeli belum diberi notifikasi")
		}
	})
	t.Run("MarkOrderReady/effects_notifies_buyer_S34", func(t *testing.T) {
		want(t, w.app.MarkOrderReady(w.buyer.session, oid), errs.Conflict)
		must(t, w.app.MarkOrderReady(w.seller.session, oid))
		if !w.has(w.buyer.id, notification.OrderReady) {
			t.Fatal("pembeli belum diberi notifikasi")
		}
	})
	t.Run("MarkOrderReceived/effects_notifies_seller_S34", func(t *testing.T) {
		want(t, w.app.MarkOrderReceived(w.seller.session, oid), errs.Conflict)
		must(t, w.app.MarkOrderReceived(w.buyer.session, oid))
		if !w.has(w.seller.id, notification.OrderReceived) {
			t.Fatal("penjual belum diberi notifikasi")
		}
	})
}

func TestPaymentAndCancel(t *testing.T) {
	w := newWorld(t)
	must(t, w.app.AddToCart(w.buyer.session, w.lamp, 2))
	ids, err := w.app.PlaceOrder(PlaceArgs{Session: w.buyer.session, HandoverType: order.Address, Address: "Jl. Kampus 1", PaymentMethod: order.TransferSim})
	must(t, err)
	oid := ids[0]
	t.Run("ReportPayment/effects_notifies_seller_S35", func(t *testing.T) {
		want(t, w.app.ReportPayment(w.seller.session, oid), errs.Forbidden)
		must(t, w.app.ReportPayment(w.buyer.session, oid))
		if !w.has(w.seller.id, notification.PaymentReported) {
			t.Fatal("penjual belum diberi notifikasi")
		}
	})
	t.Run("ConfirmPayment/effects_notifies_buyer_S36", func(t *testing.T) {
		want(t, w.app.ConfirmPayment(w.buyer.session, oid), errs.Forbidden)
		must(t, w.app.ConfirmPayment(w.seller.session, oid))
		if !w.has(w.buyer.id, notification.PaymentConfirmed) {
			t.Fatal("pembeli belum diberi notifikasi")
		}
	})
	t.Run("CancelOrder/requires_party_of_order", func(t *testing.T) {
		want(t, w.app.CancelOrder(w.outsider.session, oid), errs.Forbidden)
	})
	t.Run("CancelOrder/effects_restores_stock_and_notifies_other_party_S13_S34", func(t *testing.T) {
		before := w.stock(w.lamp)
		must(t, w.app.CancelOrder(w.buyer.session, oid))
		if w.stock(w.lamp) != before+2 {
			t.Fatalf("stok = %d, ingin %d", w.stock(w.lamp), before+2)
		}
		if !w.has(w.seller.id, notification.OrderCancelled) {
			t.Fatal("penjual belum diberi notifikasi")
		}
	})
	t.Run("CancelOrder/requires_cancellable_status", func(t *testing.T) {
		want(t, w.app.CancelOrder(w.buyer.session, oid), errs.Conflict)
	})
}

func receivedOrder(w *world) (orderID, itemID string) {
	oid := w.place(map[string]int{w.lamp: 2})[0]
	must(w.t, w.app.AcceptOrder(w.seller.session, oid))
	must(w.t, w.app.MarkOrderReady(w.seller.session, oid))
	must(w.t, w.app.MarkOrderReceived(w.buyer.session, oid))
	d, err := w.app.C.Order.Get(oid)
	must(w.t, err)
	return oid, d.Items[0].ID
}

func TestCartAndReviews(t *testing.T) {
	w := newWorld(t)
	t.Run("AddToCart/requires_buyer_role", func(t *testing.T) {
		want(t, w.app.AddToCart(w.seller.session, w.other, 1), errs.Forbidden)
	})
	t.Run("AddToCart/requires_stock_and_active_product", func(t *testing.T) {
		want(t, w.app.AddToCart(w.buyer.session, w.lamp, 99), errs.Conflict)
		want(t, w.app.AddToCart(w.buyer.session, "zz", 1), errs.NotFound)
	})
	t.Run("AddToCart/effects_adds_line", func(t *testing.T) {
		must(t, w.app.AddToCart(w.buyer.session, w.lamp, 1))
		lines, _ := w.app.C.Cart.Summary(w.buyer.id)
		if len(lines) != 1 {
			t.Fatalf("baris = %+v", lines)
		}
		must(t, w.app.C.Cart.Clear(w.buyer.id))
	})
	oid, item := receivedOrder(w)
	_ = oid
	t.Run("AddReview/requires_item_received", func(t *testing.T) {
		_, err := w.app.AddReview(w.buyer.session, "zz", w.lamp, 5, "bagus")
		want(t, err, errs.NotFound)
		_, err = w.app.AddReview(w.outsider.session, item, w.lamp, 5, "bagus")
		want(t, err, errs.Forbidden)
		_, err = w.app.AddReview("zz", item, w.lamp, 5, "bagus")
		want(t, err, errs.Unauthenticated)
	})
	var rid string
	t.Run("AddReview/effects_creates_review", func(t *testing.T) {
		var err error
		rid, err = w.app.AddReview(w.buyer.session, item, w.lamp, 5, "bagus")
		must(t, err)
	})
	t.Run("SellerReviews/effects_lists_reviews_of_own_products", func(t *testing.T) {
		rs, err := w.app.SellerReviews(w.seller.session)
		must(t, err)
		if len(rs) != 1 || rs[0].ProductTitle != "Lampu" || rs[0].Rating != 5 {
			t.Fatalf("ulasan = %+v", rs)
		}
		rs, _ = w.app.SellerReviews(w.outsider.session)
		if len(rs) != 0 {
			t.Fatalf("outsider = %+v", rs)
		}
		_, err = w.app.SellerReviews(w.buyer.session)
		want(t, err, errs.Forbidden)
	})
	t.Run("ReplyToReview/requires_seller_of_reviewed_product", func(t *testing.T) {
		want(t, w.app.ReplyToReview(w.outsider.session, rid, "terima kasih"), errs.Forbidden)
		want(t, w.app.ReplyToReview(w.buyer.session, rid, "x"), errs.Forbidden)
		want(t, w.app.ReplyToReview(w.seller.session, "zz", "x"), errs.NotFound)
	})
	t.Run("ReplyToReview/effects_sets_reply", func(t *testing.T) {
		must(t, w.app.ReplyToReview(w.seller.session, rid, "terima kasih"))
		r, _ := w.app.C.Review.Get(rid)
		if r.Reply != "terima kasih" {
			t.Fatalf("balasan = %q", r.Reply)
		}
	})
}

func TestStatsAndSummary(t *testing.T) {
	w := newWorld(t)
	_, item := receivedOrder(w)
	_, err := w.app.AddReview(w.buyer.session, item, w.lamp, 4, "ok")
	must(t, err)
	t.Run("SellerStats/requires_seller_role", func(t *testing.T) {
		_, err := w.app.SellerStats(w.buyer.session)
		want(t, err, errs.Forbidden)
	})
	t.Run("SellerStats/effects_earnings_and_rating", func(t *testing.T) {
		s, err := w.app.SellerStats(w.seller.session)
		must(t, err)
		if s.CompletedOrders != 1 || s.EarnedIDR != 100000 || s.Rating.Count != 1 || s.Rating.Avg != 4 || len(s.Products) != 1 {
			t.Fatalf("statistik = %+v", s)
		}
		s, _ = w.app.SellerStats(w.outsider.session)
		if s.Rating.Count != 0 || s.Rating.Avg != 0 {
			t.Fatalf("outsider = %+v", s)
		}
	})
	t.Run("OrderSummary/requires_admin_role", func(t *testing.T) {
		_, err := w.app.OrderSummary(w.buyer.session, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
		want(t, err, errs.Forbidden)
	})
	t.Run("OrderSummary/effects_counts_orders", func(t *testing.T) {
		r, err := w.app.OrderSummary(w.admin.session, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
		must(t, err)
		if r.OrderCount != 1 {
			t.Fatalf("laporan = %+v", r)
		}
	})
	t.Run("OrderSummary/requires_from_before_to", func(t *testing.T) {
		_, err := w.app.OrderSummary(w.admin.session, time.Now().Add(time.Hour), time.Now())
		want(t, err, errs.Invalid)
	})
}

func TestPromotionSyncs(t *testing.T) {
	w := newWorld(t)
	t.Run("ApplyPromotion/requires_seller_role", func(t *testing.T) {
		_, err := w.app.ApplyPromotion(w.buyer.session, w.lamp, 3)
		want(t, err, errs.Forbidden)
	})
	t.Run("ApplyPromotion/requires_own_active_product", func(t *testing.T) {
		_, err := w.app.ApplyPromotion(w.outsider.session, w.lamp, 3)
		want(t, err, errs.Forbidden)
		_, err = w.app.ApplyPromotion(w.seller.session, "zz", 3)
		want(t, err, errs.NotFound)
	})
	t.Run("ApplyPromotion/effects_creates_promotion", func(t *testing.T) {
		_, err := w.app.ApplyPromotion(w.seller.session, w.lamp, 3)
		must(t, err)
		if !w.app.C.Promotion.IsPromoted(w.lamp) {
			t.Fatal("produk harus dipromosikan")
		}
	})
	t.Run("SetSmallSellerShare/requires_admin_role", func(t *testing.T) {
		want(t, w.app.SetSmallSellerShare(w.buyer.session, 40), errs.Forbidden)
		must(t, w.app.SetSmallSellerShare(w.admin.session, 40))
		if w.app.C.Promotion.GetSetting().SmallSellerSharePercent != 40 {
			t.Fatal("persentase tidak berubah")
		}
	})
	t.Run("SetTotalSlots/requires_admin_role", func(t *testing.T) {
		want(t, w.app.SetTotalSlots(w.seller.session, 5), errs.Forbidden)
		must(t, w.app.SetTotalSlots(w.admin.session, 5))
		if w.app.C.Promotion.GetSetting().TotalSlots != 5 {
			t.Fatal("slot tidak berubah")
		}
	})
}

func TestRecommendations(t *testing.T) {
	w := newWorld(t)
	t.Run("requires_login", func(t *testing.T) {
		_, err := w.app.GetRecommendations("zz")
		want(t, err, errs.Unauthenticated)
	})
	t.Run("effects_empty_without_personalization_consent", func(t *testing.T) {
		_ = w.place(map[string]int{w.lamp: 1})
		r, err := w.app.GetRecommendations(w.buyer.session)
		must(t, err)
		if len(r) != 0 {
			t.Fatalf("rekomendasi = %+v", r)
		}
	})
	t.Run("effects_recommends_most_bought_category_when_enabled", func(t *testing.T) {
		must(t, w.app.C.Promotion.SetPersonalization(w.buyer.id, true))
		r, err := w.app.GetRecommendations(w.buyer.session)
		must(t, err)
		if len(r) == 0 {
			t.Fatal("rekomendasi kosong")
		}
		for _, p := range r {
			if len(p.CategoryIDs) == 0 || p.CategoryIDs[0] != w.cat {
				t.Fatalf("kategori salah: %+v", p)
			}
		}
	})
	t.Run("effects_empty_without_purchase_history", func(t *testing.T) {
		must(t, w.app.C.Promotion.SetPersonalization(w.seller.id, true))
		r, err := w.app.GetRecommendations(w.seller.session)
		must(t, err)
		if len(r) != 0 {
			t.Fatalf("rekomendasi = %+v", r)
		}
	})
}

func TestVerificationSyncs(t *testing.T) {
	w := newWorld(t)
	id, err := w.app.C.Verification.Submit(w.outsider.id, "http://bukti")
	must(t, err)
	t.Run("ApproveVerification/requires_admin_role", func(t *testing.T) {
		want(t, w.app.ApproveVerification(w.buyer.session, id), errs.Forbidden)
	})
	t.Run("RejectVerification/requires_admin_role", func(t *testing.T) {
		want(t, w.app.RejectVerification(w.buyer.session, id, "x"), errs.Forbidden)
	})
	t.Run("RejectVerification/effects_sets_rejected", func(t *testing.T) {
		must(t, w.app.RejectVerification(w.admin.session, id, "kurang jelas"))
		if w.app.C.Verification.StatusOf(w.outsider.id) != sellerverification.Rejected {
			t.Fatal("status harus REJECTED")
		}
	})
	t.Run("ApproveVerification/requires_unauthenticated_rejected", func(t *testing.T) {
		want(t, w.app.ApproveVerification("zz", id), errs.Unauthenticated)
	})
}

func TestDeleteAccount(t *testing.T) {
	w := newWorld(t)
	oid := w.place(map[string]int{w.lamp: 1})[0]
	t.Run("requires_no_open_orders", func(t *testing.T) {
		want(t, w.app.DeleteAccount(w.buyer.session, pw), errs.Conflict)
	})
	t.Run("requires_login", func(t *testing.T) {
		want(t, w.app.DeleteAccount("zz", pw), errs.Unauthenticated)
	})
	must(t, w.app.CancelOrder(w.seller.session, oid)) // buyer mendapat notifikasi pembatalan
	must(t, w.app.AddToCart(w.buyer.session, w.lamp, 1))
	t.Run("requires_correct_password", func(t *testing.T) {
		want(t, w.app.DeleteAccount(w.buyer.session, "salah-salah"), errs.Unauthenticated)
	})
	t.Run("effects_cleans_all_user_data_S24_to_S28_S37", func(t *testing.T) {
		must(t, w.app.DeleteAccount(w.buyer.session, pw))
		c := w.app.C
		if _, err := c.Promotion.GetPreferences(w.buyer.id); err == nil {
			t.Fatal("preferensi harus terhapus")
		}
		if _, err := c.Cart.Summary(w.buyer.id); err == nil {
			t.Fatal("keranjang harus terhapus")
		}
		if len(c.Community.CommunityOf(w.buyer.id)) != 0 {
			t.Fatal("keanggotaan harus terhapus")
		}
		if len(c.Notification.List(w.buyer.id, 10)) != 0 {
			t.Fatal("notifikasi harus terhapus")
		}
		d, _ := c.Order.Get(oid)
		if d.Address != "" || d.Note != "" {
			t.Fatal("alamat dan catatan harus dikosongkan")
		}
		if _, err := c.Auth.Login("bima@kampus.ac.id", pw); err == nil {
			t.Fatal("akun harus terhapus")
		}
	})
}

func cartLines(items ...string) []cart.Line {
	out := make([]cart.Line, len(items))
	for i, it := range items {
		out[i] = cart.Line{Item: it, Quantity: 1}
	}
	return out
}

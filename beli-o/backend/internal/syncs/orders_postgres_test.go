package syncs

import (
	"context"
	"os"
	"sync"
	"testing"

	"belio/internal/concepts/cart"
	"belio/internal/concepts/order"
	"belio/internal/concepts/product"
	"belio/internal/database"
	"belio/internal/id"
)

// Hanya jalan bila TEST_DATABASE_URL menunjuk database KOSONG yang sudah dimigrasi (jangan produksi).
func TestCheckoutPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL kosong")
	}
	db, err := database.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	newApp := func() *App { // instance baru = simulasi restart
		c := NewConcepts(nil)
		c.DB = db
		c.Cart, err = cart.NewWithDB(db)
		must(err)
		c.Product, err = product.NewWithDB(db)
		must(err)
		c.Order, err = order.NewWithDB(db)
		must(err)
		return New(c)
	}
	a := newApp()
	newProduct := func(seller string, stock int) string {
		p, err := a.C.Product.Create(seller, product.Input{Title: "Uji", PriceIDR: 1000, Stock: stock})
		must(err)
		return p
	}
	stockOf := func(p string) int {
		r, err := a.C.Product.Get(p)
		must(err)
		return r.Stock
	}
	args := PlaceArgs{HandoverType: order.Address, Address: "Kos A", PaymentMethod: order.COD}
	checkout := func(buyer string) ([]string, error) {
		_, groups, err := a.cartGroups(buyer)
		if err != nil {
			return nil, err
		}
		return a.placeOrderTx(buyer, args, groups)
	}

	buyer, s1, s2 := id.New(), id.New(), id.New()
	p1, p2 := newProduct(s1, 5), newProduct(s2, 1)
	must(a.C.Cart.AddItem(buyer, p1, 2))
	must(a.C.Cart.AddItem(buyer, p2, 1))

	// Gagal di tengah (stok p2 habis setelah keranjang dibaca): tidak ada yang berubah.
	_, groups, err := a.cartGroups(buyer)
	must(err)
	must(a.C.Product.ReduceStock(p2, 1))
	if _, err := a.placeOrderTx(buyer, args, groups); err == nil {
		t.Fatal("seharusnya gagal")
	}
	if lines, _ := a.C.Cart.Summary(buyer); stockOf(p1) != 5 || len(lines) != 2 || len(a.C.Order.List(buyer)) != 0 {
		t.Fatal("rollback tidak utuh")
	}
	must(a.C.Product.RestoreStock(p2, 1))

	// Checkout ganda bersamaan: tepat satu yang berhasil.
	_, groups, err = a.cartGroups(buyer)
	must(err)
	var wg sync.WaitGroup
	errsOut := make([]error, 2)
	for i := range errsOut {
		wg.Add(1)
		go func(i int) { defer wg.Done(); _, errsOut[i] = a.placeOrderTx(buyer, args, groups) }(i)
	}
	wg.Wait()
	if (errsOut[0] == nil) == (errsOut[1] == nil) {
		t.Fatalf("harus tepat satu berhasil: %v", errsOut)
	}

	a = newApp()
	orders := a.C.Order.List(buyer)
	if len(orders) != 2 || stockOf(p1) != 3 || stockOf(p2) != 0 {
		t.Fatalf("orders=%d p1=%d p2=%d", len(orders), stockOf(p1), stockOf(p2))
	}

	// Batal mengembalikan stok sekali saja.
	var first order.Row
	for _, o := range orders {
		if o.Seller == s1 {
			first = o
		}
	}
	must(a.cancelOrderTx(first.ID, buyer))
	if a.cancelOrderTx(first.ID, buyer) == nil || stockOf(p1) != 5 {
		t.Fatal("pembatalan salah")
	}

	// Siklus status, titik temu, laporan.
	point, err := a.C.Order.AddHandoverPoint("Gerbang", "", "g-"+buyer)
	must(err)
	if len(a.C.Order.ListHandoverPoints("g-"+buyer)) != 1 {
		t.Fatal("titik temu")
	}
	must(a.C.Cart.AddItem(buyer, p1, 1))
	args = PlaceArgs{HandoverType: order.MeetingPoint, HandoverPointID: point, PaymentMethod: order.QRISSim}
	ids, err := checkout(buyer)
	must(err)
	oid := ids[0]
	must(a.C.Order.ReportPayment(oid, buyer))
	must(a.C.Order.ConfirmPayment(oid, s1))
	must(a.C.Order.Accept(oid, s1))
	must(a.C.Order.MarkReady(oid, s1))
	must(a.C.Order.MarkReceived(oid, buyer))
	d, err := a.C.Order.Get(oid)
	must(err)
	ok, err := a.C.Order.IsItemReceived(d.Items[0].ID, buyer)
	must(err)
	rep := a.C.Order.SellerSummary(s1)
	if !ok || d.PaymentStatus != order.Confirmed || rep.EarnedIDR != 1000 || rep.Last30DaysIDR != 1000 {
		t.Fatalf("detail=%+v rep=%+v", d, rep)
	}
	must(a.C.Order.SetHandoverPointActive(point, false))
	if a.C.Order.Anonymize(buyer) == nil { // masih ada pesanan s2 yang PENDING
		t.Fatal("anonymize harus ditolak")
	}
}

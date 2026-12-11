package order

import (
	"testing"
	"time"

	"belio/internal/errs"
)

func want(t *testing.T, err error, code errs.Code) {
	t.Helper()
	if errs.CodeOf(err) != code {
		t.Fatalf("galat = %v, ingin kode %q", err, code)
	}
}

func lines() []Line {
	return []Line{{Item: "i1", TitleSnapshot: "Buku", UnitPriceIDR: 10000, Quantity: 2}}
}

var base = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

// setup membuat Order dengan jam tetap dan satu titik temu aktif.
func setup(t *testing.T) (*Order, string) {
	t.Helper()
	o := New(func() time.Time { return base })
	pid, err := o.AddHandoverPoint("Kantin", "Dekat gerbang", "kampus")
	want(t, err, "")
	return o, pid
}

func place(t *testing.T, o *Order, pid string, pm PaymentMethod) string {
	t.Helper()
	oid, err := o.Place("b", "s", lines(), MeetingPoint, pid, "", "catatan", pm, 1000, 0)
	want(t, err, "")
	return oid
}

func received(t *testing.T, o *Order, oid string) {
	t.Helper()
	want(t, o.Accept(oid, "s"), "")
	want(t, o.MarkReady(oid, "s"), "")
	want(t, o.MarkReceived(oid, "b"), "")
}

func TestQuote(t *testing.T) {
	o := New(nil)
	cases := []struct {
		name           string
		items          []Line
		service, deliv int
	}{
		{"requires_items_not_empty", nil, 0, 0},
		{"requires_price_positive", []Line{{Item: "i", UnitPriceIDR: 0, Quantity: 1}}, 0, 0},
		{"requires_quantity_at_least_1", []Line{{Item: "i", UnitPriceIDR: 5, Quantity: 0}}, 0, 0},
		{"requires_fees_not_negative", lines(), -1, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := o.Quote(c.items, c.service, c.deliv)
			want(t, err, errs.Invalid)
		})
	}
	t.Run("effects_computes_totals", func(t *testing.T) {
		got, err := o.Quote(lines(), 1000, 2000)
		want(t, err, "")
		if got.SubtotalIDR != 20000 || got.TotalIDR != 23000 {
			t.Fatalf("total = %+v", got)
		}
	})
}

func TestPlace(t *testing.T) {
	o, pid := setup(t)
	t.Run("requires_buyer_differs_from_seller", func(t *testing.T) {
		_, err := o.Place("x", "x", lines(), MeetingPoint, pid, "", "", COD, 0, 0)
		want(t, err, errs.Invalid)
	})
	t.Run("requires_valid_payment_method", func(t *testing.T) {
		_, err := o.Place("b", "s", lines(), MeetingPoint, pid, "", "", PaymentMethod("X"), 0, 0)
		want(t, err, errs.Invalid)
	})
	t.Run("requires_valid_handover_type", func(t *testing.T) {
		_, err := o.Place("b", "s", lines(), HandoverType("X"), pid, "", "", COD, 0, 0)
		want(t, err, errs.Invalid)
	})
	t.Run("requires_active_meeting_point", func(t *testing.T) {
		_, err := o.Place("b", "s", lines(), MeetingPoint, "zz", "", "", COD, 0, 0)
		want(t, err, errs.Invalid)
		off, _ := o.AddHandoverPoint("Tutup", "", "kampus")
		want(t, o.SetHandoverPointActive(off, false), "")
		_, err = o.Place("b", "s", lines(), MeetingPoint, off, "", "", COD, 0, 0)
		want(t, err, errs.Invalid)
	})
	t.Run("requires_address_for_delivery", func(t *testing.T) {
		_, err := o.Place("b", "s", lines(), Address, "", "  ", "", COD, 0, 0)
		want(t, err, errs.Invalid)
	})
	t.Run("requires_valid_lines", func(t *testing.T) {
		_, err := o.Place("b", "s", nil, MeetingPoint, pid, "", "", COD, 0, 0)
		want(t, err, errs.Invalid)
	})
	t.Run("effects_creates_pending_unpaid_order_with_items", func(t *testing.T) {
		oid, err := o.Place("b", "s", lines(), Address, "", "Jl. Kampus 1", "", TransferSim, 1000, 500)
		want(t, err, "")
		d, _ := o.Get(oid)
		if d.Status != Pending || d.PaymentStatus != Unpaid || len(d.Items) != 1 || d.TotalIDR != 21500 || d.HandoverPoint != "" {
			t.Fatalf("pesanan = %+v", d)
		}
	})
}

func TestAcceptReadyReceived(t *testing.T) {
	o, pid := setup(t)
	oid := place(t, o, pid, COD)
	t.Run("Accept/requires_order_exists", func(t *testing.T) {
		want(t, o.Accept("zz", "s"), errs.NotFound)
	})
	t.Run("Accept/requires_seller_of_order", func(t *testing.T) {
		want(t, o.Accept(oid, "lain"), errs.Conflict)
	})
	t.Run("MarkReady/requires_status_accepted", func(t *testing.T) {
		want(t, o.MarkReady(oid, "s"), errs.Conflict)
	})
	t.Run("Accept/effects_sets_accepted", func(t *testing.T) {
		want(t, o.Accept(oid, "s"), "")
		if d, _ := o.Get(oid); d.Status != Accepted {
			t.Fatalf("status = %s", d.Status)
		}
		want(t, o.Accept(oid, "s"), errs.Conflict) // tidak bisa dua kali
	})
	t.Run("MarkReceived/requires_status_ready", func(t *testing.T) {
		want(t, o.MarkReceived(oid, "b"), errs.Conflict)
	})
	t.Run("MarkReady/requires_seller_of_order", func(t *testing.T) {
		want(t, o.MarkReady(oid, "lain"), errs.Conflict)
	})
	t.Run("MarkReady/effects_sets_ready", func(t *testing.T) {
		want(t, o.MarkReady(oid, "s"), "")
	})
	t.Run("MarkReceived/requires_buyer_of_order", func(t *testing.T) {
		want(t, o.MarkReceived(oid, "lain"), errs.Conflict)
	})
	t.Run("MarkReceived/effects_cod_payment_confirmed", func(t *testing.T) {
		want(t, o.MarkReceived(oid, "b"), "")
		d, _ := o.Get(oid)
		if d.Status != Received || d.PaymentStatus != Confirmed {
			t.Fatalf("pesanan = %+v", d)
		}
	})
	t.Run("MarkReceived/effects_non_cod_payment_unchanged", func(t *testing.T) {
		o2, p2 := setup(t)
		id2 := place(t, o2, p2, TransferSim)
		want(t, o2.ReportPayment(id2, "b"), "")
		want(t, o2.ConfirmPayment(id2, "s"), "")
		received(t, o2, id2)
		if d, _ := o2.Get(id2); d.PaymentStatus != Confirmed {
			t.Fatalf("pembayaran = %s", d.PaymentStatus)
		}
	})
}

func TestReportAndConfirmPayment(t *testing.T) {
	o, pid := setup(t)
	cod := place(t, o, pid, COD)
	tr := place(t, o, pid, TransferSim)
	t.Run("ReportPayment/requires_buyer_of_order", func(t *testing.T) {
		want(t, o.ReportPayment(tr, "lain"), errs.Forbidden)
	})
	t.Run("ReportPayment/requires_not_cod", func(t *testing.T) {
		want(t, o.ReportPayment(cod, "b"), errs.Conflict)
	})
	t.Run("ConfirmPayment/requires_payment_reported", func(t *testing.T) {
		want(t, o.ConfirmPayment(tr, "s"), errs.Conflict)
	})
	t.Run("ReportPayment/effects_sets_reported", func(t *testing.T) {
		want(t, o.ReportPayment(tr, "b"), "")
		if d, _ := o.Get(tr); d.PaymentStatus != Reported {
			t.Fatalf("pembayaran = %s", d.PaymentStatus)
		}
	})
	t.Run("ReportPayment/requires_status_unpaid", func(t *testing.T) {
		want(t, o.ReportPayment(tr, "b"), errs.Conflict)
	})
	t.Run("ConfirmPayment/requires_seller_of_order", func(t *testing.T) {
		want(t, o.ConfirmPayment(tr, "lain"), errs.Forbidden)
	})
	t.Run("ConfirmPayment/effects_sets_confirmed", func(t *testing.T) {
		want(t, o.ConfirmPayment(tr, "s"), "")
		if d, _ := o.Get(tr); d.PaymentStatus != Confirmed {
			t.Fatalf("pembayaran = %s", d.PaymentStatus)
		}
	})
	t.Run("ConfirmPayment/requires_order_not_cancelled", func(t *testing.T) {
		o2, p2 := setup(t)
		id2 := place(t, o2, p2, QRISSim)
		want(t, o2.ReportPayment(id2, "b"), "")
		want(t, o2.Cancel(id2, "b"), "")
		want(t, o2.ConfirmPayment(id2, "s"), errs.Conflict)
	})
	t.Run("ReportPayment/requires_order_open", func(t *testing.T) {
		o2, p2 := setup(t)
		id2 := place(t, o2, p2, QRISSim)
		want(t, o2.Cancel(id2, "b"), "")
		want(t, o2.ReportPayment(id2, "b"), errs.Conflict)
	})
}

func TestCancel(t *testing.T) {
	o, pid := setup(t)
	oid := place(t, o, pid, COD)
	t.Run("requires_order_exists", func(t *testing.T) {
		want(t, o.Cancel("zz", "b"), errs.NotFound)
	})
	t.Run("requires_actor_is_party", func(t *testing.T) {
		want(t, o.Cancel(oid, "lain"), errs.Forbidden)
	})
	t.Run("effects_sets_cancelled_by_buyer_or_seller", func(t *testing.T) {
		want(t, o.Cancel(oid, "b"), "")
		if d, _ := o.Get(oid); d.Status != Cancelled {
			t.Fatalf("status = %s", d.Status)
		}
		id2 := place(t, o, pid, COD)
		want(t, o.Accept(id2, "s"), "")
		want(t, o.Cancel(id2, "s"), "") // ACCEPTED masih boleh dibatalkan
	})
	t.Run("requires_status_pending_or_accepted", func(t *testing.T) {
		want(t, o.Cancel(oid, "b"), errs.Conflict) // sudah CANCELLED
		id3 := place(t, o, pid, COD)
		received(t, o, id3)
		want(t, o.Cancel(id3, "b"), errs.Conflict)
	})
}

func TestListGetIsItemReceived(t *testing.T) {
	o, pid := setup(t)
	oid := place(t, o, pid, COD)
	t.Run("List/effects_only_own_orders", func(t *testing.T) {
		if len(o.List("b")) != 1 || len(o.List("s")) != 1 || len(o.List("lain")) != 0 {
			t.Fatal("daftar pesanan tidak sesuai pemilik")
		}
	})
	t.Run("Get/requires_order_exists", func(t *testing.T) {
		_, err := o.Get("zz")
		want(t, err, errs.NotFound)
	})
	d, _ := o.Get(oid)
	item := d.Items[0].ID
	t.Run("IsItemReceived/requires_item_exists", func(t *testing.T) {
		_, err := o.IsItemReceived("zz", "b")
		want(t, err, errs.NotFound)
	})
	t.Run("IsItemReceived/effects_false_until_received", func(t *testing.T) {
		ok, _ := o.IsItemReceived(item, "b")
		if ok {
			t.Fatal("belum diterima tetapi true")
		}
		received(t, o, oid)
		if ok, _ = o.IsItemReceived(item, "b"); !ok {
			t.Fatal("sudah diterima tetapi false")
		}
		if ok, _ = o.IsItemReceived(item, "lain"); ok {
			t.Fatal("bukan pembeli tetapi true")
		}
	})
}

func TestHandoverPoints(t *testing.T) {
	o := New(nil)
	t.Run("AddHandoverPoint/requires_name_not_blank", func(t *testing.T) {
		_, err := o.AddHandoverPoint(" ", "", "g")
		want(t, err, errs.Invalid)
	})
	t.Run("SetHandoverPointActive/requires_point_exists", func(t *testing.T) {
		want(t, o.SetHandoverPointActive("zz", true), errs.NotFound)
	})
	t.Run("ListHandoverPoints/effects_only_active_in_group", func(t *testing.T) {
		a, _ := o.AddHandoverPoint("A", "", "g1")
		_, _ = o.AddHandoverPoint("B", "", "g2")
		if got := o.ListHandoverPoints("g1"); len(got) != 1 || got[0].ID != a {
			t.Fatalf("g1 = %+v", got)
		}
		want(t, o.SetHandoverPointActive(a, false), "")
		if got := o.ListHandoverPoints("g1"); len(got) != 0 {
			t.Fatalf("g1 setelah nonaktif = %+v", got)
		}
	})
}

func TestSummaryAndSellerSummary(t *testing.T) {
	o := New(func() time.Time { return base })
	pid, _ := o.AddHandoverPoint("Kantin", "", "kampus")
	done := place(t, o, pid, COD)
	received(t, o, done)
	_ = place(t, o, pid, COD) // terbuka
	t.Run("Summary/requires_from_before_to", func(t *testing.T) {
		_, err := o.Summary(base.Add(time.Hour), base)
		want(t, err, errs.Invalid)
	})
	t.Run("Summary/effects_counts_range_and_received_total", func(t *testing.T) {
		rep, err := o.Summary(base.Add(-time.Hour), base.Add(time.Hour))
		want(t, err, "")
		if rep.OrderCount != 2 || rep.TotalIDR != 21000 || rep.ActiveSellers != 1 {
			t.Fatalf("laporan = %+v", rep)
		}
		out, _ := o.Summary(base.Add(time.Hour), base.Add(2*time.Hour))
		if out.OrderCount != 0 {
			t.Fatalf("di luar rentang = %+v", out)
		}
	})
	t.Run("SellerSummary/effects_earnings_exclude_service_fee", func(t *testing.T) {
		rep := o.SellerSummary("s")
		if rep.CompletedOrders != 1 || rep.EarnedIDR != 20000 || rep.Last30DaysIDR != 20000 || rep.OpenOrders != 1 || rep.PendingIDR != 20000 {
			t.Fatalf("laporan = %+v", rep)
		}
	})
	t.Run("SellerSummary/effects_last_30_days_excludes_old_orders", func(t *testing.T) {
		now := base
		o2 := New(func() time.Time { return now })
		p2, _ := o2.AddHandoverPoint("K", "", "g")
		now = base.Add(-40 * 24 * time.Hour)
		old := place(t, o2, p2, COD)
		received(t, o2, old)
		now = base
		rep := o2.SellerSummary("s")
		if rep.EarnedIDR != 20000 || rep.Last30DaysIDR != 0 {
			t.Fatalf("laporan = %+v", rep)
		}
	})
}

func TestAnonymize(t *testing.T) {
	o, pid := setup(t)
	oid := place(t, o, pid, COD)
	t.Run("requires_no_open_orders", func(t *testing.T) {
		want(t, o.Anonymize("b"), errs.Conflict)
	})
	t.Run("effects_clears_address_and_note", func(t *testing.T) {
		want(t, o.Cancel(oid, "b"), "")
		want(t, o.Anonymize("b"), "")
		d, _ := o.Get(oid)
		if d.Address != "" || d.Note != "" {
			t.Fatalf("pesanan = %+v", d)
		}
	})
}

// Accept: pesanan non-COD hanya boleh diterima setelah pembayaran CONFIRMED.
func TestAcceptRequiresConfirmedPaymentUnlessCOD(t *testing.T) {
	o := New(nil)
	place := func(method string) string {
		id, err := o.Place("b", "s", []Line{{Item: "i", TitleSnapshot: "A", UnitPriceIDR: 1000, Quantity: 1}}, Address, "", "jl", "", PaymentMethod(method), 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	for _, method := range []string{"QRIS_SIM", "TRANSFER_SIM"} {
		id := place(method)
		want(t, o.Accept(id, "s"), errs.Conflict) // UNPAID
		want(t, o.ReportPayment(id, "b"), "")
		want(t, o.Accept(id, "s"), errs.Conflict) // REPORTED
		want(t, o.ConfirmPayment(id, "s"), "")
		want(t, o.Accept(id, "s"), "")
	}
	want(t, o.Accept(place("COD"), "s"), "")
}

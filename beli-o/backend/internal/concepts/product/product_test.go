package product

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

func ptr(n int) *int { return &n }

// clock menghasilkan waktu yang naik satu detik setiap dipanggil.
func clock() func() time.Time {
	t := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	return func() time.Time { t = t.Add(time.Second); return t }
}

func setup() (*Product, string) {
	p := New(clock())
	return p, p.AddCategory("Buku")
}

func input(cat string) Input {
	return Input{Title: "Kalkulus", Description: "Edisi 9", PriceIDR: 50000, Stock: 3, ImageURL: "", CategoryIDs: []string{cat}}
}

func TestCreate(t *testing.T) {
	p, cat := setup()
	cases := []struct {
		name string
		mut  func(*Input)
	}{
		{"requires_title_not_blank", func(i *Input) { i.Title = "  " }},
		{"requires_price_positive", func(i *Input) { i.PriceIDR = 0 }},
		{"requires_stock_not_negative", func(i *Input) { i.Stock = -1 }},
		{"requires_known_categories", func(i *Input) { i.CategoryIDs = []string{"zz"} }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := input(cat)
			c.mut(&in)
			_, err := p.Create("s1", in)
			want(t, err, errs.Invalid)
		})
	}
	t.Run("effects_creates_active_product", func(t *testing.T) {
		pid, err := p.Create("s1", input(cat))
		want(t, err, "")
		r, _ := p.Get(pid)
		if r.Status != Active || r.Seller != "s1" || r.Stock != 3 {
			t.Fatalf("baris = %+v", r)
		}
	})
}

func TestUpdate(t *testing.T) {
	p, cat := setup()
	pid, _ := p.Create("s1", input(cat))
	t.Run("requires_owned_by_seller", func(t *testing.T) {
		want(t, p.Update(pid, "lain", input(cat)), errs.Forbidden)
		want(t, p.Update("zz", "s1", input(cat)), errs.NotFound)
	})
	t.Run("requires_valid_input", func(t *testing.T) {
		in := input(cat)
		in.PriceIDR = -5
		want(t, p.Update(pid, "s1", in), errs.Invalid)
	})
	t.Run("effects_changes_fields", func(t *testing.T) {
		in := input(cat)
		in.Title, in.PriceIDR = "Aljabar", 70000
		want(t, p.Update(pid, "s1", in), "")
		r, _ := p.Get(pid)
		if r.Title != "Aljabar" || r.PriceIDR != 70000 {
			t.Fatalf("baris = %+v", r)
		}
	})
	t.Run("requires_not_taken_down", func(t *testing.T) {
		want(t, p.TakeDown(pid, "melanggar"), "")
		want(t, p.Update(pid, "s1", input(cat)), errs.Conflict)
	})
}

func TestArchiveUnarchive(t *testing.T) {
	p, cat := setup()
	pid, _ := p.Create("s1", input(cat))
	t.Run("Archive/requires_owned_by_seller", func(t *testing.T) {
		want(t, p.Archive(pid, "lain"), errs.Forbidden)
	})
	t.Run("Unarchive/requires_status_archived", func(t *testing.T) {
		want(t, p.Unarchive(pid, "s1"), errs.Conflict)
	})
	t.Run("Archive/effects_sets_archived", func(t *testing.T) {
		want(t, p.Archive(pid, "s1"), "")
		r, _ := p.Get(pid)
		if r.Status != Archived {
			t.Fatalf("status = %s", r.Status)
		}
	})
	t.Run("Archive/requires_status_active", func(t *testing.T) {
		want(t, p.Archive(pid, "s1"), errs.Conflict)
	})
	t.Run("Unarchive/effects_sets_active", func(t *testing.T) {
		want(t, p.Unarchive(pid, "s1"), "")
		r, _ := p.Get(pid)
		if r.Status != Active {
			t.Fatalf("status = %s", r.Status)
		}
	})
}

func TestGet(t *testing.T) {
	p, cat := setup()
	pid, _ := p.Create("s1", input(cat))
	t.Run("requires_product_exists", func(t *testing.T) {
		_, err := p.Get("zz")
		want(t, err, errs.NotFound)
	})
	t.Run("GetMany/skips_unknown_ids", func(t *testing.T) {
		if got := p.GetMany([]string{pid, "zz"}); len(got) != 1 {
			t.Fatalf("hasil = %+v", got)
		}
	})
	t.Run("effects_returns_copy", func(t *testing.T) {
		r, _ := p.Get(pid)
		r.CategoryIDs[0] = "diubah"
		r2, _ := p.Get(pid)
		if r2.CategoryIDs[0] != cat {
			t.Fatal("perubahan salinan memengaruhi data")
		}
	})
}

func TestListSearchFilter(t *testing.T) {
	p, cat := setup()
	cat2 := p.AddCategory("Elektronik")
	a, _ := p.Create("s1", Input{Title: "Kalkulus", PriceIDR: 50000, Stock: 1, CategoryIDs: []string{cat}})
	b, _ := p.Create("s2", Input{Title: "Kalkulator", Description: "ilmiah", PriceIDR: 120000, Stock: 1, CategoryIDs: []string{cat2}})
	_ = p.Archive(a, "s1")
	base := SearchArgs{Page: 1, PageSize: 10}
	t.Run("requires_page_at_least_1", func(t *testing.T) {
		x := base
		x.Page = 0
		_, err := p.ListSearchFilter(x)
		want(t, err, errs.Invalid)
	})
	t.Run("requires_page_size_1_to_50", func(t *testing.T) {
		for _, n := range []int{0, 51} {
			x := base
			x.PageSize = n
			_, err := p.ListSearchFilter(x)
			want(t, err, errs.Invalid)
		}
	})
	t.Run("requires_valid_price_range", func(t *testing.T) {
		x := base
		x.MinPriceIDR, x.MaxPriceIDR = ptr(100), ptr(50)
		_, err := p.ListSearchFilter(x)
		want(t, err, errs.Invalid)
		x.MinPriceIDR, x.MaxPriceIDR = ptr(-1), nil
		_, err = p.ListSearchFilter(x)
		want(t, err, errs.Invalid)
	})
	t.Run("effects_only_active_products", func(t *testing.T) {
		got, _ := p.ListSearchFilter(base)
		if len(got) != 1 || got[0].ID != b {
			t.Fatalf("hasil = %+v", got)
		}
	})
	t.Run("effects_filters_query_category_price_seller", func(t *testing.T) {
		x := base
		x.Query = "ILMIAH"
		if got, _ := p.ListSearchFilter(x); len(got) != 1 {
			t.Fatalf("query: %+v", got)
		}
		x = base
		x.CategoryID = cat
		if got, _ := p.ListSearchFilter(x); len(got) != 0 {
			t.Fatalf("kategori: %+v", got)
		}
		x = base
		x.MinPriceIDR = ptr(200000)
		if got, _ := p.ListSearchFilter(x); len(got) != 0 {
			t.Fatalf("harga: %+v", got)
		}
		x = base
		x.FilterBySeller, x.SellerIDs = true, []string{"s2"}
		if got, _ := p.ListSearchFilter(x); len(got) != 1 {
			t.Fatalf("penjual: %+v", got)
		}
		x.SellerIDs = nil
		if got, _ := p.ListSearchFilter(x); len(got) != 0 {
			t.Fatalf("penjual kosong: %+v", got)
		}
	})
	t.Run("effects_paginates_newest_first", func(t *testing.T) {
		c, _ := p.Create("s2", Input{Title: "Baru", PriceIDR: 1000, Stock: 1})
		x := SearchArgs{Page: 1, PageSize: 1}
		got, _ := p.ListSearchFilter(x)
		if len(got) != 1 || got[0].ID != c {
			t.Fatalf("halaman 1 = %+v", got)
		}
		x.Page = 2
		got, _ = p.ListSearchFilter(x)
		if len(got) != 1 || got[0].ID != b {
			t.Fatalf("halaman 2 = %+v", got)
		}
		x.Page = 9
		if got, _ = p.ListSearchFilter(x); len(got) != 0 {
			t.Fatalf("halaman 9 = %+v", got)
		}
	})
}

func TestListBySeller(t *testing.T) {
	p, cat := setup()
	a, _ := p.Create("s1", input(cat))
	_, _ = p.Create("s2", input(cat))
	_ = p.Archive(a, "s1")
	t.Run("effects_only_own_products", func(t *testing.T) {
		if got := p.ListBySeller("s1", ""); len(got) != 1 {
			t.Fatalf("hasil = %+v", got)
		}
	})
	t.Run("effects_filters_by_status", func(t *testing.T) {
		if got := p.ListBySeller("s1", Active); len(got) != 0 {
			t.Fatalf("hasil = %+v", got)
		}
		if got := p.ListBySeller("s1", Archived); len(got) != 1 {
			t.Fatalf("hasil = %+v", got)
		}
	})
}

func TestTakeDown(t *testing.T) {
	p, cat := setup()
	pid, _ := p.Create("s1", input(cat))
	t.Run("requires_product_exists", func(t *testing.T) {
		want(t, p.TakeDown("zz", "x"), errs.NotFound)
	})
	t.Run("requires_reason_not_blank", func(t *testing.T) {
		want(t, p.TakeDown(pid, " "), errs.Invalid)
	})
	t.Run("effects_sets_taken_down_with_reason", func(t *testing.T) {
		want(t, p.TakeDown(pid, "palsu"), "")
		r, _ := p.Get(pid)
		if r.Status != TakenDown || r.TakedownReason != "palsu" {
			t.Fatalf("baris = %+v", r)
		}
	})
	t.Run("requires_not_already_taken_down", func(t *testing.T) {
		want(t, p.TakeDown(pid, "lagi"), errs.Conflict)
	})
}

func TestStock(t *testing.T) {
	p, cat := setup()
	pid, _ := p.Create("s1", input(cat)) // stok 3
	t.Run("ReduceStock/requires_quantity_at_least_1", func(t *testing.T) {
		want(t, p.ReduceStock(pid, 0), errs.Invalid)
	})
	t.Run("ReduceStock/requires_stock_sufficient", func(t *testing.T) {
		want(t, p.ReduceStock(pid, 4), errs.Conflict)
		r, _ := p.Get(pid)
		if r.Stock != 3 {
			t.Fatalf("stok = %d, penolakan tidak boleh mengubah stok", r.Stock)
		}
	})
	t.Run("ReduceStock/effects_decrements_stock", func(t *testing.T) {
		want(t, p.ReduceStock(pid, 2), "")
		r, _ := p.Get(pid)
		if r.Stock != 1 {
			t.Fatalf("stok = %d", r.Stock)
		}
	})
	t.Run("RestoreStock/requires_quantity_at_least_1", func(t *testing.T) {
		want(t, p.RestoreStock(pid, 0), errs.Invalid)
	})
	t.Run("RestoreStock/effects_increments_stock", func(t *testing.T) {
		want(t, p.RestoreStock(pid, 2), "")
		r, _ := p.Get(pid)
		if r.Stock != 3 {
			t.Fatalf("stok = %d", r.Stock)
		}
	})
	t.Run("requires_product_exists", func(t *testing.T) {
		want(t, p.ReduceStock("zz", 1), errs.NotFound)
		want(t, p.RestoreStock("zz", 1), errs.NotFound)
	})
}

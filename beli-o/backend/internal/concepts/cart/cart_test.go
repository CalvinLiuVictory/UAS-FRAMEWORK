package cart

import (
	"testing"

	"belio/internal/errs"
)

func want(t *testing.T, err error, code errs.Code) {
	t.Helper()
	if errs.CodeOf(err) != code {
		t.Fatalf("galat = %v, ingin kode %q", err, code)
	}
}

func TestAddItem(t *testing.T) {
	t.Run("requires_quantity_at_least_1", func(t *testing.T) {
		c := New(nil)
		for _, q := range []int{0, -1} {
			want(t, c.AddItem("b", "i1", q), errs.Invalid)
		}
		_, err := c.Summary("b")
		want(t, err, errs.NotFound) // penolakan tidak membuat keranjang
	})
	t.Run("effects_merges_same_item_into_one_line", func(t *testing.T) {
		c := New(nil)
		_ = c.AddItem("b", "i1", 1)
		_ = c.AddItem("b", "i1", 2)
		lines, _ := c.Summary("b")
		if len(lines) != 1 || lines[0].Quantity != 3 {
			t.Fatalf("baris = %+v", lines)
		}
	})
}

func TestUpdateQuantity(t *testing.T) {
	c := New(nil)
	_ = c.AddItem("b", "i1", 1)
	_ = c.AddItem("lain", "i2", 1)
	lines, _ := c.Summary("b")
	id := lines[0].ID
	t.Run("requires_item_owned_by_buyer", func(t *testing.T) {
		want(t, c.UpdateQuantity(id, "lain", 5), errs.NotFound)
		want(t, c.UpdateQuantity("zz", "b", 5), errs.NotFound)
	})
	t.Run("requires_new_quantity_at_least_1", func(t *testing.T) {
		want(t, c.UpdateQuantity(id, "b", 0), errs.Invalid)
	})
	t.Run("effects_sets_quantity", func(t *testing.T) {
		want(t, c.UpdateQuantity(id, "b", 9), "")
		got, _ := c.Summary("b")
		if got[0].Quantity != 9 {
			t.Fatalf("quantity = %d", got[0].Quantity)
		}
	})
}

func TestRemoveItem(t *testing.T) {
	c := New(nil)
	_ = c.AddItem("b", "i1", 1)
	lines, _ := c.Summary("b")
	t.Run("requires_item_owned_by_buyer", func(t *testing.T) {
		want(t, c.RemoveItem(lines[0].ID, "lain"), errs.NotFound)
	})
	t.Run("effects_removes_line_then_not_found", func(t *testing.T) {
		want(t, c.RemoveItem(lines[0].ID, "b"), "")
		got, _ := c.Summary("b")
		if len(got) != 0 {
			t.Fatal("baris belum terhapus")
		}
		want(t, c.RemoveItem(lines[0].ID, "b"), errs.NotFound)
	})
}

func TestRequiresCartExists(t *testing.T) {
	c := New(nil)
	_, err := c.Summary("b")
	want(t, err, errs.NotFound)
	want(t, c.Clear("b"), errs.NotFound)
	want(t, c.RemoveItems("b", []string{"i1"}), errs.NotFound)
}

func TestRemoveItemsAndClear(t *testing.T) {
	c := New(nil)
	_ = c.AddItem("b", "i1", 1)
	_ = c.AddItem("b", "i2", 1)
	_ = c.AddItem("lain", "i1", 1)
	t.Run("removeItems_effects_only_listed_items_of_this_buyer", func(t *testing.T) {
		want(t, c.RemoveItems("b", []string{"i1"}), "")
		got, _ := c.Summary("b")
		if len(got) != 1 || got[0].Item != "i2" {
			t.Fatalf("sisa = %+v", got)
		}
		other, _ := c.Summary("lain")
		if len(other) != 1 {
			t.Fatal("keranjang pembeli lain ikut terhapus")
		}
	})
	t.Run("clear_effects_empties_cart_but_keeps_it", func(t *testing.T) {
		want(t, c.Clear("b"), "")
		got, err := c.Summary("b")
		if err != nil || len(got) != 0 {
			t.Fatalf("got %v err %v", got, err)
		}
	})
}

func TestDeleteCart(t *testing.T) {
	c := New(nil)
	_ = c.AddItem("b", "i1", 1)
	c.DeleteCart("b")
	c.DeleteCart("b") // idempoten
	_, err := c.Summary("b")
	want(t, err, errs.NotFound)
}

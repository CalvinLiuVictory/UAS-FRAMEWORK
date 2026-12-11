// Package cart: concept Cart. Tidak boleh mengimpor concept lain.
package cart

import (
	"database/sql"
	"sync"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

type Line struct {
	ID       string
	Cart     string
	Item     string
	Quantity int
}

type cartRow struct {
	id, buyer string
	updatedAt time.Time
}

type Cart struct {
	mu    sync.Mutex
	now   func() time.Time
	db    *sql.DB
	carts []*cartRow
	lines []*Line
}

func New(now func() time.Time) *Cart {
	if now == nil {
		now = time.Now
	}
	return &Cart{now: now}
}

func (c *Cart) cartOf(buyer string) *cartRow {
	for _, r := range c.carts {
		if r.buyer == buyer {
			return r
		}
	}
	return nil
}

func (c *Cart) needCart(buyer string) (*cartRow, error) {
	r := c.cartOf(buyer)
	if r == nil {
		return nil, errs.New(errs.NotFound, "Keranjang tidak ada")
	}
	return r, nil
}

func (c *Cart) owned(cartItemID, buyer string) (*Line, *cartRow, error) {
	var l *Line
	for _, x := range c.lines {
		if x.ID == cartItemID {
			l = x
		}
	}
	if l == nil {
		return nil, nil, errs.New(errs.NotFound, "Item keranjang tidak ada")
	}
	r := c.cartOf(buyer)
	if r == nil || r.id != l.Cart {
		return nil, nil, errs.New(errs.NotFound, "Item keranjang bukan milik pembeli")
	}
	return l, r, nil
}

func (c *Cart) drop(keep func(*Line) bool) {
	out := c.lines[:0]
	for _, l := range c.lines {
		if keep(l) {
			out = append(out, l)
		}
	}
	c.lines = out
}

// AddItem: requires quantity >= 1. effects: menambah atau menggabungkan baris item.
func (c *Cart) AddItem(buyer, item string, quantity int) error {
	if c.db != nil {
		return c.addItemDB(buyer, item, quantity)
	}
	if quantity < 1 {
		return errs.New(errs.Invalid, "quantity minimal 1")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	r := c.cartOf(buyer)
	if r == nil {
		r = &cartRow{id: id.New(), buyer: buyer}
		c.carts = append(c.carts, r)
	}
	r.updatedAt = c.now()
	for _, l := range c.lines {
		if l.Cart == r.id && l.Item == item {
			l.Quantity += quantity
			return nil
		}
	}
	c.lines = append(c.lines, &Line{ID: id.New(), Cart: r.id, Item: item, Quantity: quantity})
	return nil
}

// UpdateQuantity: requires baris milik pembeli dan newQuantity >= 1.
func (c *Cart) UpdateQuantity(cartItemID, buyer string, newQuantity int) error {
	if c.db != nil {
		return c.updateQuantityDB(cartItemID, buyer, newQuantity)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	l, r, err := c.owned(cartItemID, buyer)
	if err != nil {
		return err
	}
	if newQuantity < 1 {
		return errs.New(errs.Invalid, "newQuantity minimal 1")
	}
	l.Quantity = newQuantity
	r.updatedAt = c.now()
	return nil
}

// RemoveItem: requires baris milik pembeli.
func (c *Cart) RemoveItem(cartItemID, buyer string) error {
	if c.db != nil {
		return c.removeItemDB(cartItemID, buyer)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	l, r, err := c.owned(cartItemID, buyer)
	if err != nil {
		return err
	}
	c.drop(func(x *Line) bool { return x.ID != l.ID })
	r.updatedAt = c.now()
	return nil
}

// RemoveItems: requires keranjang ada. effects: menghapus baris untuk item dalam removeSet.
func (c *Cart) RemoveItems(buyer string, removeSet []string) error {
	if c.db != nil {
		return c.removeItemsDB(buyer, removeSet)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	r, err := c.needCart(buyer)
	if err != nil {
		return err
	}
	c.drop(func(x *Line) bool {
		if x.Cart != r.id {
			return true
		}
		for _, it := range removeSet {
			if it == x.Item {
				return false
			}
		}
		return true
	})
	r.updatedAt = c.now()
	return nil
}

// Clear: requires keranjang ada.
func (c *Cart) Clear(buyer string) error {
	if c.db != nil {
		return c.clearDB(buyer)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	r, err := c.needCart(buyer)
	if err != nil {
		return err
	}
	c.drop(func(x *Line) bool { return x.Cart != r.id })
	return nil
}

// Summary: requires keranjang ada.
func (c *Cart) Summary(buyer string) ([]Line, error) {
	if c.db != nil {
		return c.summaryDB(buyer)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	r, err := c.needCart(buyer)
	if err != nil {
		return nil, err
	}
	out := []Line{}
	for _, l := range c.lines {
		if l.Cart == r.id {
			out = append(out, *l)
		}
	}
	return out, nil
}

// DeleteCart: tidak ada requires; aman dipanggil berulang.
func (c *Cart) DeleteCart(buyer string) {
	if c.db != nil {
		c.deleteCartDB(buyer)
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	r := c.cartOf(buyer)
	if r == nil {
		return
	}
	c.drop(func(x *Line) bool { return x.Cart != r.id })
	out := c.carts[:0]
	for _, x := range c.carts {
		if x != r {
			out = append(out, x)
		}
	}
	c.carts = out
}

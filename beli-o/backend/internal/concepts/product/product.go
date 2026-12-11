// Package product: concept Product. Tidak boleh mengimpor concept lain.
package product

import (
	"cmp"
	"database/sql"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

type Status string

const (
	Active    Status = "ACTIVE"
	Archived  Status = "ARCHIVED"
	TakenDown Status = "TAKEN_DOWN"
)

// Input adalah data yang diisi penjual saat membuat atau mengubah produk.
type Input struct {
	Title       string
	Description string
	PriceIDR    int
	Stock       int
	ImageURL    string
	CategoryIDs []string
}

// Row adalah satu produk. Seller dan CategoryIDs hanya ID (milik concept lain).
type Row struct {
	ID             string
	Seller         string
	Title          string
	Description    string
	PriceIDR       int
	Stock          int
	ImageURL       string
	Status         Status
	TakedownReason string
	CategoryIDs    []string
	CreatedAt      time.Time
}

type Category struct{ ID, Name string }

// SearchArgs: MinPriceIDR dan MaxPriceIDR nil berarti tanpa batas.
// FilterBySeller true dengan SellerIDs kosong menghasilkan daftar kosong.
type SearchArgs struct {
	Query          string
	CategoryID     string
	FilterBySeller bool
	SellerIDs      []string
	MinPriceIDR    *int
	MaxPriceIDR    *int
	Page           int
	PageSize       int
}

type Product struct {
	// db bukan nil berarti penyimpanan memakai PostgreSQL (lihat postgres.go); selain itu memori.
	db   *sql.DB
	mu   sync.Mutex
	now  func() time.Time
	cats []Category
	rows []*Row
}

func New(now func() time.Time) *Product {
	if now == nil {
		now = time.Now
	}
	return &Product{now: now}
}

func (p *Product) find(productID string) (*Row, error) {
	for _, r := range p.rows {
		if r.ID == productID {
			return r, nil
		}
	}
	return nil, errs.New(errs.NotFound, "Produk tidak ada")
}

func (p *Product) owned(productID, seller string) (*Row, error) {
	r, err := p.find(productID)
	if err != nil {
		return nil, err
	}
	if r.Seller != seller {
		return nil, errs.New(errs.Forbidden, "Bukan produk milik penjual")
	}
	return r, nil
}

func (p *Product) validate(in Input) error {
	if strings.TrimSpace(in.Title) == "" {
		return errs.New(errs.Invalid, "title wajib")
	}
	if in.PriceIDR <= 0 {
		return errs.New(errs.Invalid, "priceIdr harus > 0")
	}
	if in.Stock < 0 {
		return errs.New(errs.Invalid, "stock minimal 0")
	}
	known := map[string]bool{}
	for _, c := range p.cats {
		known[c.ID] = true
	}
	for _, c := range in.CategoryIDs {
		if !known[c] {
			return errs.New(errs.Invalid, "Kategori tidak dikenal")
		}
	}
	return nil
}

func clone(r *Row) Row {
	out := *r
	out.CategoryIDs = append([]string(nil), r.CategoryIDs...)
	return out
}

// ListCategories: urut abjad, "Lainnya" paling bawah.
func (p *Product) ListCategories() []Category {
	out := p.categories()
	last := func(c Category) int {
		if c.Name == "Lainnya" {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(out, func(a, b Category) int {
		return cmp.Or(cmp.Compare(last(a), last(b)), cmp.Compare(a.Name, b.Name))
	})
	return out
}

func (p *Product) categories() []Category {
	if p.db != nil {
		return p.listCategoriesDB()
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]Category(nil), p.cats...)
}

// AddCategory: effects: menambah kategori dan mengembalikan ID-nya.
func (p *Product) AddCategory(name string) string {
	if p.db != nil {
		return p.addCategoryDB(name)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	c := Category{ID: id.New(), Name: name}
	p.cats = append(p.cats, c)
	return c.ID
}

// Create: requires title tidak kosong, priceIdr > 0, stock >= 0, kategori dikenal.
// effects: produk baru berstatus ACTIVE.
func (p *Product) Create(seller string, in Input) (string, error) {
	if p.db != nil {
		return p.createDB(seller, in)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.validate(in); err != nil {
		return "", err
	}
	r := &Row{
		ID: id.New(), Seller: seller, Title: in.Title, Description: in.Description,
		PriceIDR: in.PriceIDR, Stock: in.Stock, ImageURL: in.ImageURL,
		Status: Active, CategoryIDs: append([]string(nil), in.CategoryIDs...), CreatedAt: p.now(),
	}
	p.rows = append(p.rows, r)
	return r.ID, nil
}

// Update: requires produk milik penjual, belum TAKEN_DOWN, input valid.
func (p *Product) Update(productID, seller string, in Input) error {
	if p.db != nil {
		return p.updateDB(productID, seller, in)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	r, err := p.owned(productID, seller)
	if err != nil {
		return err
	}
	if r.Status == TakenDown {
		return errs.New(errs.Conflict, "Produk sudah diturunkan")
	}
	if err := p.validate(in); err != nil {
		return err
	}
	r.Title, r.Description, r.PriceIDR, r.Stock, r.ImageURL = in.Title, in.Description, in.PriceIDR, in.Stock, in.ImageURL
	r.CategoryIDs = append([]string(nil), in.CategoryIDs...)
	return nil
}

// Archive: requires milik penjual dan status ACTIVE.
func (p *Product) Archive(productID, seller string) error {
	if p.db != nil {
		return p.transition(productID, seller, Active, Archived, "Produk tidak ACTIVE")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	r, err := p.owned(productID, seller)
	if err != nil {
		return err
	}
	if r.Status != Active {
		return errs.New(errs.Conflict, "Produk tidak ACTIVE")
	}
	r.Status = Archived
	return nil
}

// Unarchive: requires milik penjual dan status ARCHIVED.
func (p *Product) Unarchive(productID, seller string) error {
	if p.db != nil {
		return p.transition(productID, seller, Archived, Active, "Produk tidak ARCHIVED")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	r, err := p.owned(productID, seller)
	if err != nil {
		return err
	}
	if r.Status != Archived {
		return errs.New(errs.Conflict, "Produk tidak ARCHIVED")
	}
	r.Status = Active
	return nil
}

func (p *Product) Get(productID string) (Row, error) {
	if p.db != nil {
		return p.getDB(productID)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	r, err := p.find(productID)
	if err != nil {
		return Row{}, err
	}
	return clone(r), nil
}

// GetMany melewati ID yang tidak ada.
func (p *Product) GetMany(productIDs []string) []Row {
	if p.db != nil {
		return p.getManyDB(productIDs)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	out := []Row{}
	for _, pid := range productIDs {
		if r, err := p.find(pid); err == nil {
			out = append(out, clone(r))
		}
	}
	return out
}

// ListSearchFilter: requires page >= 1, pageSize 1..50, rentang harga valid.
// Hanya produk ACTIVE, terbaru lebih dulu.
func (p *Product) ListSearchFilter(a SearchArgs) ([]Row, error) {
	if a.Page < 1 {
		return nil, errs.New(errs.Invalid, "page minimal 1")
	}
	if a.PageSize < 1 || a.PageSize > 50 {
		return nil, errs.New(errs.Invalid, "pageSize 1 sampai 50")
	}
	if a.MinPriceIDR != nil || a.MaxPriceIDR != nil {
		lo := 0
		if a.MinPriceIDR != nil {
			lo = *a.MinPriceIDR
		}
		if lo < 0 || (a.MaxPriceIDR != nil && lo > *a.MaxPriceIDR) {
			return nil, errs.New(errs.Invalid, "Rentang harga tidak valid")
		}
	}
	if a.FilterBySeller && len(a.SellerIDs) == 0 {
		return []Row{}, nil
	}
	if p.db != nil {
		return p.searchDB(a)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	q := strings.ToLower(strings.TrimSpace(a.Query))
	sellers := map[string]bool{}
	for _, s := range a.SellerIDs {
		sellers[s] = true
	}
	hits := []Row{}
	for _, r := range p.rows {
		if r.Status != Active {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(r.Title), q) && !strings.Contains(strings.ToLower(r.Description), q) {
			continue
		}
		if a.CategoryID != "" {
			found := false
			for _, c := range r.CategoryIDs {
				if c == a.CategoryID {
					found = true
				}
			}
			if !found {
				continue
			}
		}
		if a.FilterBySeller && !sellers[r.Seller] {
			continue
		}
		if a.MinPriceIDR != nil && r.PriceIDR < *a.MinPriceIDR {
			continue
		}
		if a.MaxPriceIDR != nil && r.PriceIDR > *a.MaxPriceIDR {
			continue
		}
		hits = append(hits, clone(r))
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].CreatedAt.After(hits[j].CreatedAt) })
	start := (a.Page - 1) * a.PageSize
	if start >= len(hits) {
		return []Row{}, nil
	}
	end := start + a.PageSize
	if end > len(hits) {
		end = len(hits)
	}
	return hits[start:end], nil
}

// ListBySeller: statusFilter kosong berarti semua status.
func (p *Product) ListBySeller(seller string, statusFilter Status) []Row {
	if p.db != nil {
		return p.listBySellerDB(seller, statusFilter)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	out := []Row{}
	for _, r := range p.rows {
		if r.Seller == seller && (statusFilter == "" || r.Status == statusFilter) {
			out = append(out, clone(r))
		}
	}
	return out
}

// TakeDown (moderasi admin): requires belum TAKEN_DOWN dan reason tidak kosong.
func (p *Product) TakeDown(productID, reason string) error {
	if p.db != nil {
		return p.takeDownDB(productID, reason)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	r, err := p.find(productID)
	if err != nil {
		return err
	}
	if r.Status == TakenDown {
		return errs.New(errs.Conflict, "Produk sudah diturunkan")
	}
	if strings.TrimSpace(reason) == "" {
		return errs.New(errs.Invalid, "reason wajib")
	}
	r.Status, r.TakedownReason = TakenDown, reason
	return nil
}

// ReduceStock: requires quantity >= 1 dan stok cukup.
func (p *Product) ReduceStock(productID string, quantity int) error {
	if p.db != nil {
		return p.reduceStockDB(productID, quantity)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	r, err := p.find(productID)
	if err != nil {
		return err
	}
	if quantity < 1 {
		return errs.New(errs.Invalid, "quantity minimal 1")
	}
	if r.Stock < quantity {
		return errs.New(errs.Conflict, "Stok tidak cukup")
	}
	r.Stock -= quantity
	return nil
}

// RestoreStock: requires quantity >= 1.
func (p *Product) RestoreStock(productID string, quantity int) error {
	if p.db != nil {
		return p.restoreStockDB(productID, quantity)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	r, err := p.find(productID)
	if err != nil {
		return err
	}
	if quantity < 1 {
		return errs.New(errs.Invalid, "quantity minimal 1")
	}
	r.Stock += quantity
	return nil
}

package product

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"belio/internal/errs"
	"belio/internal/id"
)

// NewWithDB membuat Product yang menyimpan data di PostgreSQL (tabel Product, Category, ProductCategory).
// Kontrak (requires/effects) sama dengan versi memori; hanya penyimpanannya yang berbeda.
func NewWithDB(db *sql.DB) (*Product, error) {
	if db == nil {
		return nil, errors.New("koneksi PostgreSQL tidak boleh nil")
	}
	p := New(nil)
	p.db = db
	return p, nil
}

const productCols = `p."id", p."sellerId", p."title", p."description", p."priceIdr", p."stock",
	COALESCE(p."imageUrl", ''), p."status"::text, COALESCE(p."takedownReason", ''), p."createdAt"`

type scanner interface{ Scan(dest ...any) error }

func scanRow(s scanner) (Row, error) {
	var r Row
	var status string
	if err := s.Scan(&r.ID, &r.Seller, &r.Title, &r.Description, &r.PriceIDR, &r.Stock,
		&r.ImageURL, &status, &r.TakedownReason, &r.CreatedAt); err != nil {
		return Row{}, err
	}
	r.Status = Status(status)
	r.CategoryIDs = []string{}
	return r, nil
}

// placeholders menghasilkan "$start,$start+1,..." untuk n argumen.
func placeholders(start, n int) string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = fmt.Sprintf("$%d", start+i)
	}
	return strings.Join(parts, ",")
}

func toAny(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

// attachCategories mengisi CategoryIDs semua baris dengan satu query tambahan.
func (p *Product) attachCategories(rows []Row) error {
	if len(rows) == 0 {
		return nil
	}
	idx := make(map[string]int, len(rows))
	ids := make([]string, len(rows))
	for i, r := range rows {
		idx[r.ID] = i
		ids[i] = r.ID
	}
	rs, err := p.db.Query(`SELECT "productId", "categoryId" FROM "ProductCategory"
		WHERE "productId" IN (`+placeholders(1, len(ids))+`) ORDER BY "categoryId"`, toAny(ids)...)
	if err != nil {
		return fmt.Errorf("baca kategori produk: %w", err)
	}
	defer func() { _ = rs.Close() }()
	for rs.Next() {
		var pid, cid string
		if err := rs.Scan(&pid, &cid); err != nil {
			return fmt.Errorf("baca kategori produk: %w", err)
		}
		if i, ok := idx[pid]; ok {
			rows[i].CategoryIDs = append(rows[i].CategoryIDs, cid)
		}
	}
	return rs.Err()
}

// collect membaca seluruh baris hasil query produk lalu melengkapi kategorinya.
func (p *Product) collect(query string, args ...any) ([]Row, error) {
	rs, err := p.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query produk: %w", err)
	}
	out := []Row{}
	for rs.Next() {
		r, err := scanRow(rs)
		if err != nil {
			_ = rs.Close()
			return nil, fmt.Errorf("baca produk: %w", err)
		}
		out = append(out, r)
	}
	if err := rs.Err(); err != nil {
		_ = rs.Close()
		return nil, fmt.Errorf("baca produk: %w", err)
	}
	_ = rs.Close() // koneksi dilepas sebelum query kategori
	if err := p.attachCategories(out); err != nil {
		return nil, err
	}
	return out, nil
}

func (p *Product) validateDB(q interface {
	Query(string, ...any) (*sql.Rows, error)
}, in Input) error {
	if strings.TrimSpace(in.Title) == "" {
		return errs.New(errs.Invalid, "title wajib")
	}
	if in.PriceIDR <= 0 {
		return errs.New(errs.Invalid, "priceIdr harus > 0")
	}
	if in.Stock < 0 {
		return errs.New(errs.Invalid, "stock minimal 0")
	}
	uniq := map[string]bool{}
	var ids []string
	for _, c := range in.CategoryIDs {
		if !uniq[c] {
			uniq[c] = true
			ids = append(ids, c)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rs, err := q.Query(`SELECT "id" FROM "Category" WHERE "id" IN (`+placeholders(1, len(ids))+`)`, toAny(ids)...)
	if err != nil {
		return fmt.Errorf("cek kategori: %w", err)
	}
	defer func() { _ = rs.Close() }()
	found := 0
	for rs.Next() {
		found++
	}
	if err := rs.Err(); err != nil {
		return fmt.Errorf("cek kategori: %w", err)
	}
	if found != len(ids) {
		return errs.New(errs.Invalid, "Kategori tidak dikenal")
	}
	return nil
}

func (p *Product) listCategoriesDB() []Category {
	rs, err := p.db.Query(`SELECT "id", "name" FROM "Category" ORDER BY "name", "id"`)
	if err != nil {
		slog.Error("product: baca kategori gagal", "err", err)
		return []Category{}
	}
	defer func() { _ = rs.Close() }()
	out := []Category{}
	for rs.Next() {
		var c Category
		if err := rs.Scan(&c.ID, &c.Name); err != nil {
			slog.Error("product: baca kategori gagal", "err", err)
			return []Category{}
		}
		out = append(out, c)
	}
	return out
}

func (p *Product) addCategoryDB(name string) string {
	cid := id.New()
	if _, err := p.db.Exec(`INSERT INTO "Category" ("id", "name") VALUES ($1, $2)`, cid, name); err != nil {
		slog.Error("product: tambah kategori gagal", "err", err)
		return ""
	}
	return cid
}

func (p *Product) createDB(seller string, in Input) (string, error) {
	tx, err := p.db.Begin()
	if err != nil {
		return "", fmt.Errorf("mulai transaksi buat produk: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := p.validateDB(tx, in); err != nil {
		return "", err
	}
	pid := id.New()
	if _, err := tx.Exec(`INSERT INTO "Product"
		("id", "sellerId", "title", "description", "priceIdr", "stock", "imageUrl", "status", "createdAt")
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), 'ACTIVE', $8)`,
		pid, seller, in.Title, in.Description, in.PriceIDR, in.Stock, in.ImageURL, p.now().UTC()); err != nil {
		return "", fmt.Errorf("simpan produk: %w", err)
	}
	if err := setCategories(tx, pid, in.CategoryIDs); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit produk: %w", err)
	}
	return pid, nil
}

type execer interface {
	Exec(string, ...any) (sql.Result, error)
}

func setCategories(tx execer, productID string, cats []string) error {
	if _, err := tx.Exec(`DELETE FROM "ProductCategory" WHERE "productId" = $1`, productID); err != nil {
		return fmt.Errorf("hapus kategori produk: %w", err)
	}
	seen := map[string]bool{}
	for _, c := range cats {
		if seen[c] {
			continue
		}
		seen[c] = true
		if _, err := tx.Exec(`INSERT INTO "ProductCategory" ("productId", "categoryId") VALUES ($1, $2)`, productID, c); err != nil {
			return fmt.Errorf("simpan kategori produk: %w", err)
		}
	}
	return nil
}

func (p *Product) updateDB(productID, seller string, in Input) error {
	tx, err := p.db.Begin()
	if err != nil {
		return fmt.Errorf("mulai transaksi ubah produk: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var owner, status string
	err = tx.QueryRow(`SELECT "sellerId", "status"::text FROM "Product" WHERE "id" = $1 FOR UPDATE`, productID).Scan(&owner, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return errs.New(errs.NotFound, "Produk tidak ada")
	}
	if err != nil {
		return fmt.Errorf("baca produk: %w", err)
	}
	if owner != seller {
		return errs.New(errs.Forbidden, "Bukan produk milik penjual")
	}
	if Status(status) == TakenDown {
		return errs.New(errs.Conflict, "Produk sudah diturunkan")
	}
	if err := p.validateDB(tx, in); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE "Product" SET "title"=$2, "description"=$3, "priceIdr"=$4, "stock"=$5, "imageUrl"=NULLIF($6, '')
		WHERE "id"=$1`, productID, in.Title, in.Description, in.PriceIDR, in.Stock, in.ImageURL); err != nil {
		return fmt.Errorf("ubah produk: %w", err)
	}
	if err := setCategories(tx, productID, in.CategoryIDs); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit ubah produk: %w", err)
	}
	return nil
}

// transition mengubah status secara atomik bila milik penjual dan status sekarang == from.
// Bila tidak ada baris yang berubah, penyebabnya dicari agar galatnya sama dengan versi memori.
func (p *Product) transition(productID, seller string, from, to Status, conflictMsg string) error {
	res, err := p.db.Exec(`UPDATE "Product" SET "status" = $4::"ProductStatus"
		WHERE "id" = $1 AND "sellerId" = $2 AND "status" = $3::"ProductStatus"`, productID, seller, string(from), string(to))
	if err != nil {
		return fmt.Errorf("ubah status produk: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 1 {
		return nil
	}
	var owner string
	err = p.db.QueryRow(`SELECT "sellerId" FROM "Product" WHERE "id" = $1`, productID).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return errs.New(errs.NotFound, "Produk tidak ada")
	}
	if err != nil {
		return fmt.Errorf("baca produk: %w", err)
	}
	if owner != seller {
		return errs.New(errs.Forbidden, "Bukan produk milik penjual")
	}
	return errs.New(errs.Conflict, conflictMsg)
}

func (p *Product) getDB(productID string) (Row, error) {
	rows, err := p.collect(`SELECT `+productCols+` FROM "Product" p WHERE p."id" = $1`, productID)
	if err != nil {
		return Row{}, err
	}
	if len(rows) == 0 {
		return Row{}, errs.New(errs.NotFound, "Produk tidak ada")
	}
	return rows[0], nil
}

func (p *Product) getManyDB(ids []string) []Row {
	if len(ids) == 0 {
		return []Row{}
	}
	rows, err := p.collect(`SELECT `+productCols+` FROM "Product" p WHERE p."id" IN (`+placeholders(1, len(ids))+`)`, toAny(ids)...)
	if err != nil {
		slog.Error("product: GetMany gagal", "err", err)
		return []Row{}
	}
	// Pertahankan urutan permintaan dan lewati ID yang tidak ada, sama seperti versi memori.
	byID := make(map[string]Row, len(rows))
	for _, r := range rows {
		byID[r.ID] = r
	}
	out := []Row{}
	for _, pid := range ids {
		if r, ok := byID[pid]; ok {
			out = append(out, r)
		}
	}
	return out
}

// escapeLike meloloskan karakter khusus LIKE agar pencarian tetap berupa "mengandung teks".
func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

func (p *Product) searchDB(a SearchArgs) ([]Row, error) {
	where := []string{`p."status" = 'ACTIVE'`}
	var args []any
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	if q := strings.ToLower(strings.TrimSpace(a.Query)); q != "" {
		n := arg("%" + escapeLike(q) + "%")
		where = append(where, `(LOWER(p."title") LIKE `+n+` ESCAPE '\' OR LOWER(p."description") LIKE `+n+` ESCAPE '\')`)
	}
	if a.CategoryID != "" {
		where = append(where, `EXISTS (SELECT 1 FROM "ProductCategory" pc WHERE pc."productId" = p."id" AND pc."categoryId" = `+arg(a.CategoryID)+`)`)
	}
	if a.FilterBySeller {
		ph := make([]string, len(a.SellerIDs))
		for i, s := range a.SellerIDs {
			ph[i] = arg(s)
		}
		where = append(where, `p."sellerId" IN (`+strings.Join(ph, ",")+`)`)
	}
	if a.MinPriceIDR != nil {
		where = append(where, `p."priceIdr" >= `+arg(*a.MinPriceIDR))
	}
	if a.MaxPriceIDR != nil {
		where = append(where, `p."priceIdr" <= `+arg(*a.MaxPriceIDR))
	}
	limit, offset := arg(a.PageSize), arg((a.Page-1)*a.PageSize)
	return p.collect(`SELECT `+productCols+` FROM "Product" p WHERE `+strings.Join(where, " AND ")+
		` ORDER BY p."createdAt" DESC, p."id" DESC LIMIT `+limit+` OFFSET `+offset, args...)
}

func (p *Product) listBySellerDB(seller string, statusFilter Status) []Row {
	q := `SELECT ` + productCols + ` FROM "Product" p WHERE p."sellerId" = $1`
	args := []any{seller}
	if statusFilter != "" {
		q += ` AND p."status" = $2::"ProductStatus"`
		args = append(args, string(statusFilter))
	}
	rows, err := p.collect(q+` ORDER BY p."createdAt" DESC, p."id" DESC`, args...)
	if err != nil {
		slog.Error("product: ListBySeller gagal", "err", err)
		return []Row{}
	}
	return rows
}

func (p *Product) takeDownDB(productID, reason string) error {
	// Urutan pengecekan sama dengan versi memori: ada, belum diturunkan, lalu alasan.
	var status string
	err := p.db.QueryRow(`SELECT "status"::text FROM "Product" WHERE "id" = $1`, productID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return errs.New(errs.NotFound, "Produk tidak ada")
	}
	if err != nil {
		return fmt.Errorf("baca produk: %w", err)
	}
	if Status(status) == TakenDown {
		return errs.New(errs.Conflict, "Produk sudah diturunkan")
	}
	if strings.TrimSpace(reason) == "" {
		return errs.New(errs.Invalid, "reason wajib")
	}
	res, err := p.db.Exec(`UPDATE "Product" SET "status" = 'TAKEN_DOWN', "takedownReason" = $2
		WHERE "id" = $1 AND "status" <> 'TAKEN_DOWN'`, productID, reason)
	if err != nil {
		return fmt.Errorf("turunkan produk: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errs.New(errs.Conflict, "Produk sudah diturunkan")
	}
	return nil
}

// reduceStockDB memakai satu UPDATE bersyarat sehingga tidak ada race oversell antar permintaan.
func (p *Product) reduceStockDB(productID string, quantity int) error {
	if quantity < 1 {
		return errs.New(errs.Invalid, "quantity minimal 1")
	}
	res, err := p.db.Exec(`UPDATE "Product" SET "stock" = "stock" - $2 WHERE "id" = $1 AND "stock" >= $2`, productID, quantity)
	if err != nil {
		return fmt.Errorf("kurangi stok: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 1 {
		return nil
	}
	var exists bool
	if err := p.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM "Product" WHERE "id" = $1)`, productID).Scan(&exists); err != nil {
		return fmt.Errorf("baca produk: %w", err)
	}
	if !exists {
		return errs.New(errs.NotFound, "Produk tidak ada")
	}
	return errs.New(errs.Conflict, "Stok tidak cukup")
}

func (p *Product) restoreStockDB(productID string, quantity int) error {
	if quantity < 1 {
		return errs.New(errs.Invalid, "quantity minimal 1")
	}
	res, err := p.db.Exec(`UPDATE "Product" SET "stock" = "stock" + $2 WHERE "id" = $1`, productID, quantity)
	if err != nil {
		return fmt.Errorf("pulihkan stok: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errs.New(errs.NotFound, "Produk tidak ada")
	}
	return nil
}

// ReserveStockTx mengurangi stok dalam transaksi pemanggil (checkout).
// requires produk ACTIVE dan stok cukup.
func (p *Product) ReserveStockTx(tx *sql.Tx, productID string, quantity int) error {
	res, err := tx.Exec(`UPDATE "Product" SET "stock" = "stock" - $2
		WHERE "id" = $1 AND "status" = 'ACTIVE' AND "stock" >= $2`, productID, quantity)
	if err != nil {
		return fmt.Errorf("kurangi stok: %w", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errs.New(errs.Conflict, "Stok tidak cukup")
	}
	return nil
}

// RestoreStockTx mengembalikan stok dalam transaksi pemanggil (pembatalan).
func (p *Product) RestoreStockTx(tx *sql.Tx, productID string, quantity int) error {
	res, err := tx.Exec(`UPDATE "Product" SET "stock" = "stock" + $2 WHERE "id" = $1`, productID, quantity)
	if err != nil {
		return fmt.Errorf("pulihkan stok: %w", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errs.New(errs.NotFound, "Produk tidak ada")
	}
	return nil
}

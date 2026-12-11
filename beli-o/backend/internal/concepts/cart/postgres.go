package cart

import (
	"database/sql"
	"errors"
	"fmt"

	"belio/internal/errs"
	"belio/internal/id"
)

// NewWithDB membuat Cart yang menggunakan PostgreSQL.
func NewWithDB(db *sql.DB) (*Cart, error) {
	if db == nil {
		return nil, errors.New("koneksi PostgreSQL tidak boleh nil")
	}

	c := New(nil)
	c.db = db
	return c, nil
}

// AddItemDB menambah atau menggabungkan item dalam keranjang.
func (c *Cart) addItemDB(buyer, item string, quantity int) error {
	if quantity < 1 {
		return errs.New(errs.Invalid, "quantity minimal 1")
	}

	tx, err := c.db.Begin()
	if err != nil {
		return fmt.Errorf("mulai transaksi tambah item keranjang: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	cartID := id.New()

	_, err = tx.Exec(`
		INSERT INTO "Cart" ("id", "buyerId", "updatedAt")
		VALUES ($1, $2, NOW())
		ON CONFLICT ("buyerId") DO NOTHING
	`, cartID, buyer)
	if err != nil {
		return fmt.Errorf("buat keranjang: %w", err)
	}

	var actualCartID string
	err = tx.QueryRow(`
		SELECT "id"
		FROM "Cart"
		WHERE "buyerId" = $1
		FOR UPDATE
	`, buyer).Scan(&actualCartID)
	if err != nil {
		return fmt.Errorf("ambil keranjang: %w", err)
	}

	_, err = tx.Exec(`
		INSERT INTO "CartItem" ("id", "cartId", "itemId", "quantity")
		VALUES ($1, $2, $3, $4)
		ON CONFLICT ("cartId", "itemId")
		DO UPDATE SET "quantity" = "CartItem"."quantity" + EXCLUDED."quantity"
	`, id.New(), actualCartID, item, quantity)
	if err != nil {
		return fmt.Errorf("simpan item keranjang: %w", err)
	}

	_, err = tx.Exec(`
		UPDATE "Cart"
		SET "updatedAt" = NOW()
		WHERE "id" = $1
	`, actualCartID)
	if err != nil {
		return fmt.Errorf("perbarui waktu keranjang: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tambah item keranjang: %w", err)
	}

	return nil
}

func (c *Cart) updateQuantityDB(cartItemID, buyer string, quantity int) error {
	if quantity < 1 {
		return errs.New(errs.Invalid, "newQuantity minimal 1")
	}

	result, err := c.db.Exec(`
		UPDATE "CartItem" AS ci
		SET "quantity" = $1
		FROM "Cart" AS c
		WHERE ci."id" = $2
		  AND ci."cartId" = c."id"
		  AND c."buyerId" = $3
	`, quantity, cartItemID, buyer)
	if err != nil {
		return fmt.Errorf("perbarui kuantitas item keranjang: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("periksa item keranjang: %w", err)
	}
	if affected == 0 {
		var exists bool
		err := c.db.QueryRow(`
			SELECT EXISTS (
				SELECT 1
				FROM "CartItem" AS ci
				JOIN "Cart" AS c ON c."id" = ci."cartId"
				WHERE ci."id" = $1
			)
		`, cartItemID).Scan(&exists)
		if err != nil {
			return fmt.Errorf("periksa kepemilikan item: %w", err)
		}
		if !exists {
			return errs.New(errs.NotFound, "Item keranjang tidak ada")
		}
		return errs.New(errs.NotFound, "Item keranjang bukan milik pembeli")
	}

	_, err = c.db.Exec(`
		UPDATE "Cart"
		SET "updatedAt" = NOW()
		WHERE "buyerId" = $1
	`, buyer)
	if err != nil {
		return fmt.Errorf("perbarui waktu keranjang: %w", err)
	}

	return nil
}

func (c *Cart) removeItemDB(cartItemID, buyer string) error {
	result, err := c.db.Exec(`
		DELETE FROM "CartItem" AS ci
		USING "Cart" AS c
		WHERE ci."id" = $1
		  AND ci."cartId" = c."id"
		  AND c."buyerId" = $2
	`, cartItemID, buyer)
	if err != nil {
		return fmt.Errorf("hapus item keranjang: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("periksa item terhapus: %w", err)
	}
	if affected == 0 {
		return errs.New(errs.NotFound, "Item keranjang tidak ada atau bukan milik pembeli")
	}

	_, err = c.db.Exec(`
		UPDATE "Cart"
		SET "updatedAt" = NOW()
		WHERE "buyerId" = $1
	`, buyer)
	if err != nil {
		return fmt.Errorf("perbarui waktu keranjang: %w", err)
	}

	return nil
}

func (c *Cart) removeItemsDB(buyer string, removeSet []string) error {
	var cartID string
	err := c.db.QueryRow(`
		SELECT "id"
		FROM "Cart"
		WHERE "buyerId" = $1
	`, buyer).Scan(&cartID)

	if errors.Is(err, sql.ErrNoRows) {
		return errs.New(errs.NotFound, "Keranjang tidak ada")
	}
	if err != nil {
		return fmt.Errorf("ambil keranjang: %w", err)
	}

	if len(removeSet) == 0 {
		return nil
	}
	_, err = c.db.Exec(`
    DELETE FROM "CartItem"
    WHERE "cartId" = $1
      AND "itemId" = ANY($2)
`, cartID, removeSet)
	if err != nil {
		return fmt.Errorf("hapus beberapa item keranjang: %w", err)
	}

	_, err = c.db.Exec(`
		UPDATE "Cart"
		SET "updatedAt" = NOW()
		WHERE "id" = $1
	`, cartID)
	if err != nil {
		return fmt.Errorf("perbarui waktu keranjang: %w", err)
	}

	return nil
}

func (c *Cart) clearDB(buyer string) error {
	result, err := c.db.Exec(`
		DELETE FROM "CartItem"
		WHERE "cartId" = (
			SELECT "id" FROM "Cart" WHERE "buyerId" = $1
		)
	`, buyer)
	if err != nil {
		return fmt.Errorf("kosongkan keranjang: %w", err)
	}

	_ = result

	var exists bool
	err = c.db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM "Cart" WHERE "buyerId" = $1
		)
	`, buyer).Scan(&exists)
	if err != nil {
		return fmt.Errorf("periksa keranjang: %w", err)
	}
	if !exists {
		return errs.New(errs.NotFound, "Keranjang tidak ada")
	}

	return nil
}

func (c *Cart) summaryDB(buyer string) ([]Line, error) {
	var cartID string
	err := c.db.QueryRow(`
		SELECT "id"
		FROM "Cart"
		WHERE "buyerId" = $1
	`, buyer).Scan(&cartID)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, errs.New(errs.NotFound, "Keranjang tidak ada")
	}
	if err != nil {
		return nil, fmt.Errorf("ambil keranjang: %w", err)
	}

	rows, err := c.db.Query(`
		SELECT "id", "cartId", "itemId", "quantity"
		FROM "CartItem"
		WHERE "cartId" = $1
		ORDER BY "id"
	`, cartID)
	if err != nil {
		return nil, fmt.Errorf("ambil item keranjang: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := []Line{}
	for rows.Next() {
		var line Line
		if err := rows.Scan(&line.ID, &line.Cart, &line.Item, &line.Quantity); err != nil {
			return nil, fmt.Errorf("baca item keranjang: %w", err)
		}
		out = append(out, line)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi item keranjang: %w", err)
	}

	return out, nil
}

func (c *Cart) deleteCartDB(buyer string) {
	_, _ = c.db.Exec(`
		DELETE FROM "Cart"
		WHERE "buyerId" = $1
	`, buyer)
}

// TakeItemTx mengeluarkan satu barang dari keranjang dalam transaksi pemanggil (checkout).
// requires barang masih ada dengan jumlah yang sama; ini mencegah checkout ganda.
func (c *Cart) TakeItemTx(tx *sql.Tx, buyer, item string, quantity int) error {
	res, err := tx.Exec(`DELETE FROM "CartItem"
		WHERE "cartId" = (SELECT "id" FROM "Cart" WHERE "buyerId" = $1)
		  AND "itemId" = $2 AND "quantity" = $3`, buyer, item, quantity)
	if err != nil {
		return fmt.Errorf("ambil item keranjang: %w", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errs.New(errs.Conflict, "Isi keranjang berubah, muat ulang halaman")
	}
	return nil
}

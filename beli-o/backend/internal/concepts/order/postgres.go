package order

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

// NewWithDB membuat Order yang menyimpan data di PostgreSQL (tabel Order, OrderItem, HandoverPoint).
// Aturan requires/effects sama dengan versi memori.
func NewWithDB(db *sql.DB) (*Order, error) {
	if db == nil {
		return nil, errors.New("koneksi PostgreSQL tidak boleh nil")
	}
	o := New(nil)
	o.db = db
	return o, nil
}

const orderCols = `"id", "buyerId", "sellerId", "status"::text, "handoverType"::text,
	COALESCE("handoverPointId", ''), COALESCE("address", ''), COALESCE("note", ''),
	"paymentMethod"::text, "paymentStatus"::text,
	"subtotalIdr", "serviceFeeIdr", "deliveryFeeIdr", "totalIdr", "placedAt"`

func scanOrder(s interface{ Scan(...any) error }) (Row, error) {
	var r Row
	err := s.Scan(&r.ID, &r.Buyer, &r.Seller, &r.Status, &r.HandoverType,
		&r.HandoverPoint, &r.Address, &r.Note, &r.PaymentMethod, &r.PaymentStatus,
		&r.SubtotalIDR, &r.ServiceFeeIDR, &r.DeliveryFeeIDR, &r.TotalIDR, &r.PlacedAt)
	return r, err
}

func (o *Order) queryOrders(where string, args ...any) ([]Row, error) {
	rs, err := o.db.Query(`SELECT `+orderCols+` FROM "Order" WHERE `+where+` ORDER BY "placedAt", "id"`, args...)
	if err != nil {
		return nil, fmt.Errorf("query pesanan: %w", err)
	}
	defer func() { _ = rs.Close() }()
	out := []Row{}
	for rs.Next() {
		r, err := scanOrder(rs)
		if err != nil {
			return nil, fmt.Errorf("baca pesanan: %w", err)
		}
		out = append(out, r)
	}
	return out, rs.Err()
}

// inTx menjalankan fn dalam satu transaksi.
func (o *Order) inTx(fn func(*sql.Tx) error) error {
	tx, err := o.db.Begin()
	if err != nil {
		return fmt.Errorf("mulai transaksi pesanan: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit pesanan: %w", err)
	}
	return nil
}

// PlaceTx sama dengan Place, tetapi memakai transaksi milik pemanggil.
func (o *Order) PlaceTx(tx *sql.Tx, buyer, seller string, items []Line, ht HandoverType, pointID, address, note string, pm PaymentMethod, serviceFee, deliveryFee int) (string, error) {
	t, err := validatePlace(buyer, seller, items, ht, pm, serviceFee, deliveryFee)
	if err != nil {
		return "", err
	}
	if ht == MeetingPoint {
		var active bool
		err := tx.QueryRow(`SELECT "isActive" FROM "HandoverPoint" WHERE "id" = $1 FOR SHARE`, pointID).Scan(&active)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("baca titik temu: %w", err)
		}
		if !active {
			return "", errs.New(errs.Invalid, "Titik temu tidak tersedia")
		}
	} else {
		pointID = ""
		if err := requireAddress(address); err != nil {
			return "", err
		}
	}
	orderID := id.New()
	if _, err := tx.Exec(`INSERT INTO "Order"
		("id", "buyerId", "sellerId", "status", "handoverType", "handoverPointId", "address", "note",
		 "paymentMethod", "paymentStatus", "subtotalIdr", "serviceFeeIdr", "deliveryFeeIdr", "totalIdr", "placedAt")
		VALUES ($1, $2, $3, 'PENDING', $4, NULLIF($5, ''), $6, $7, $8, 'UNPAID', $9, $10, $11, $12, $13)`,
		orderID, buyer, seller, string(ht), pointID, address, note, string(pm),
		t.SubtotalIDR, t.ServiceFeeIDR, t.DeliveryFeeIDR, t.TotalIDR, o.now().UTC()); err != nil {
		return "", fmt.Errorf("simpan pesanan: %w", err)
	}
	for _, l := range items {
		if _, err := tx.Exec(`INSERT INTO "OrderItem" ("id", "orderId", "itemId", "titleSnapshot", "unitPriceIdr", "quantity")
			VALUES ($1, $2, $3, $4, $5, $6)`, id.New(), orderID, l.Item, l.TitleSnapshot, l.UnitPriceIDR, l.Quantity); err != nil {
			return "", fmt.Errorf("simpan item pesanan: %w", err)
		}
	}
	return orderID, nil
}

func (o *Order) placeDB(buyer, seller string, items []Line, ht HandoverType, pointID, address, note string, pm PaymentMethod, serviceFee, deliveryFee int) (orderID string, err error) {
	err = o.inTx(func(tx *sql.Tx) error {
		orderID, err = o.PlaceTx(tx, buyer, seller, items, ht, pointID, address, note, pm, serviceFee, deliveryFee)
		return err
	})
	if err != nil {
		return "", err
	}
	return orderID, nil
}

// mutateTx mengunci baris pesanan, menerapkan aturan, lalu menyimpan statusnya.
func mutateTx(tx *sql.Tx, orderID string, rule func(*Row) error) error {
	r, err := scanOrder(tx.QueryRow(`SELECT `+orderCols+` FROM "Order" WHERE "id" = $1 FOR UPDATE`, orderID))
	if errors.Is(err, sql.ErrNoRows) {
		return errs.New(errs.NotFound, "Pesanan tidak ada")
	}
	if err != nil {
		return fmt.Errorf("baca pesanan: %w", err)
	}
	if err := rule(&r); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE "Order" SET "status" = $2, "paymentStatus" = $3 WHERE "id" = $1`,
		orderID, string(r.Status), string(r.PaymentStatus)); err != nil {
		return fmt.Errorf("ubah pesanan: %w", err)
	}
	return nil
}

func (o *Order) mutateDB(orderID string, rule func(*Row) error) error {
	return o.inTx(func(tx *sql.Tx) error { return mutateTx(tx, orderID, rule) })
}

// CancelTx sama dengan Cancel dalam transaksi pemanggil, dan mengembalikan barang pesanan.
func (o *Order) CancelTx(tx *sql.Tx, orderID, actor string) ([]Line, error) {
	if err := mutateTx(tx, orderID, cancel(actor)); err != nil {
		return nil, err
	}
	rs, err := tx.Query(`SELECT "itemId", "titleSnapshot", "unitPriceIdr", "quantity"
		FROM "OrderItem" WHERE "orderId" = $1 ORDER BY "itemId"`, orderID)
	if err != nil {
		return nil, fmt.Errorf("baca item pesanan: %w", err)
	}
	defer func() { _ = rs.Close() }()
	out := []Line{}
	for rs.Next() {
		var l Line
		if err := rs.Scan(&l.Item, &l.TitleSnapshot, &l.UnitPriceIDR, &l.Quantity); err != nil {
			return nil, fmt.Errorf("baca item pesanan: %w", err)
		}
		out = append(out, l)
	}
	return out, rs.Err()
}

func (o *Order) listDB(user string) []Row {
	rows, err := o.queryOrders(`"buyerId" = $1 OR "sellerId" = $1`, user)
	if err != nil {
		slog.Error("order: List gagal", "err", err)
		return []Row{}
	}
	return rows
}

func (o *Order) getDB(orderID string) (Detail, error) {
	r, err := scanOrder(o.db.QueryRow(`SELECT `+orderCols+` FROM "Order" WHERE "id" = $1`, orderID))
	if errors.Is(err, sql.ErrNoRows) {
		return Detail{}, errs.New(errs.NotFound, "Pesanan tidak ada")
	}
	if err != nil {
		return Detail{}, fmt.Errorf("baca pesanan: %w", err)
	}
	rs, err := o.db.Query(`SELECT "id", "orderId", "itemId", "titleSnapshot", "unitPriceIdr", "quantity"
		FROM "OrderItem" WHERE "orderId" = $1 ORDER BY "id"`, orderID)
	if err != nil {
		return Detail{}, fmt.Errorf("baca item pesanan: %w", err)
	}
	defer func() { _ = rs.Close() }()
	d := Detail{Row: r, Items: []ItemRow{}}
	for rs.Next() {
		var it ItemRow
		if err := rs.Scan(&it.ID, &it.Order, &it.Item, &it.TitleSnapshot, &it.UnitPriceIDR, &it.Quantity); err != nil {
			return Detail{}, fmt.Errorf("baca item pesanan: %w", err)
		}
		d.Items = append(d.Items, it)
	}
	return d, rs.Err()
}

func (o *Order) isItemReceivedDB(orderItemID, buyer string) (bool, error) {
	var ok bool
	err := o.db.QueryRow(`SELECT o."buyerId" = $2 AND o."status" = 'RECEIVED'
		FROM "OrderItem" i JOIN "Order" o ON o."id" = i."orderId" WHERE i."id" = $1`, orderItemID, buyer).Scan(&ok)
	if errors.Is(err, sql.ErrNoRows) {
		return false, errs.New(errs.NotFound, "Item pesanan tidak ada")
	}
	if err != nil {
		return false, fmt.Errorf("baca item pesanan: %w", err)
	}
	return ok, nil
}

func (o *Order) addPointDB(name, description, group string) (string, error) {
	pointID := id.New()
	if _, err := o.db.Exec(`INSERT INTO "HandoverPoint" ("id", "name", "description", "isActive", "groupId")
		VALUES ($1, $2, $3, TRUE, NULLIF($4, ''))`, pointID, name, description, group); err != nil {
		return "", fmt.Errorf("simpan titik temu: %w", err)
	}
	return pointID, nil
}

func (o *Order) setPointActiveDB(pointID string, active bool) error {
	res, err := o.db.Exec(`UPDATE "HandoverPoint" SET "isActive" = $2 WHERE "id" = $1`, pointID, active)
	if err != nil {
		return fmt.Errorf("ubah titik temu: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errs.New(errs.NotFound, "Titik temu tidak ada")
	}
	return nil
}

func (o *Order) listPointsDB(group string) []HandoverPoint {
	out := []HandoverPoint{}
	rs, err := o.db.Query(`SELECT "id", "name", COALESCE("description", ''), "isActive", COALESCE("groupId", '')
		FROM "HandoverPoint" WHERE "isActive" AND COALESCE("groupId", '') = $1 ORDER BY "name", "id"`, group)
	if err != nil {
		slog.Error("order: ListHandoverPoints gagal", "err", err)
		return out
	}
	defer func() { _ = rs.Close() }()
	for rs.Next() {
		var h HandoverPoint
		if err := rs.Scan(&h.ID, &h.Name, &h.Description, &h.IsActive, &h.Group); err != nil {
			slog.Error("order: ListHandoverPoints gagal", "err", err)
			return []HandoverPoint{}
		}
		out = append(out, h)
	}
	return out
}

func (o *Order) summaryDB(from, to time.Time) (Report, error) {
	rows, err := o.queryOrders(`"placedAt" >= $1 AND "placedAt" <= $2`, from.UTC(), to.UTC())
	if err != nil {
		return Report{}, err
	}
	return report(rows), nil
}

func (o *Order) sellerSummaryDB(seller string) SellerReport {
	rows, err := o.queryOrders(`"sellerId" = $1`, seller)
	if err != nil {
		slog.Error("order: SellerSummary gagal", "err", err)
		return SellerReport{}
	}
	return o.sellerReport(rows)
}

func (o *Order) anonymizeDB(user string) error {
	return o.inTx(func(tx *sql.Tx) error {
		var open bool
		if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM "Order" WHERE ("buyerId" = $1 OR "sellerId" = $1)
			AND "status" IN ('PENDING', 'ACCEPTED', 'READY'))`, user).Scan(&open); err != nil {
			return fmt.Errorf("cek pesanan terbuka: %w", err)
		}
		if open {
			return errs.New(errs.Conflict, "Masih ada pesanan terbuka")
		}
		if _, err := tx.Exec(`UPDATE "Order" SET "address" = NULL, "note" = NULL WHERE "buyerId" = $1 OR "sellerId" = $1`, user); err != nil {
			return fmt.Errorf("anonimkan pesanan: %w", err)
		}
		return nil
	})
}

package syncs

import (
	"database/sql"
	"fmt"
	"log/slog"
	"sort"

	"belio/internal/concepts/notification"
	"belio/internal/concepts/order"
)

func (a *App) inTx(fn func(*sql.Tx) error) error {
	tx, err := a.C.DB.Begin()
	if err != nil {
		return fmt.Errorf("mulai transaksi: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaksi: %w", err)
	}
	return nil
}

// placeOrderTx: keranjang, stok, dan pesanan semua penjual berubah bersama atau tidak sama sekali.
func (a *App) placeOrderTx(user string, args PlaceArgs, groups []sellerGroup) ([]string, error) {
	var lines []order.Line
	for _, g := range groups {
		lines = append(lines, g.Lines...)
	}
	// Urutan kunci baris yang tetap mencegah deadlock antar pembeli.
	sort.Slice(lines, func(i, j int) bool { return lines[i].Item < lines[j].Item })

	var placed []string
	err := a.inTx(func(tx *sql.Tx) error {
		for _, l := range lines {
			if err := a.C.Cart.TakeItemTx(tx, user, l.Item, l.Quantity); err != nil {
				return err
			}
			if err := a.C.Product.ReserveStockTx(tx, l.Item, l.Quantity); err != nil {
				return err
			}
		}
		for _, g := range groups {
			oid, err := a.C.Order.PlaceTx(tx, user, g.Seller, g.Lines, args.HandoverType, args.HandoverPointID,
				args.Address, args.Note, args.PaymentMethod, ServiceFeeIDR, FeeFor(args.HandoverType))
			if err != nil {
				return err
			}
			placed = append(placed, oid)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// Pesanan sudah tersimpan: gagal notifikasi tidak boleh membuat checkout tampak gagal.
	for i, g := range groups {
		if _, err := a.C.Notification.Notify(g.Seller, notification.OrderPlaced, placed[i]); err != nil {
			slog.Error("notifikasi pesanan gagal", "order", placed[i], "err", err)
		}
	}
	return placed, nil
}

// cancelOrderTx: status pesanan dan pengembalian stok dalam satu transaksi.
func (a *App) cancelOrderTx(orderID, user string) error {
	return a.inTx(func(tx *sql.Tx) error {
		lines, err := a.C.Order.CancelTx(tx, orderID, user)
		if err != nil {
			return err
		}
		for _, l := range lines {
			if err := a.C.Product.RestoreStockTx(tx, l.Item, l.Quantity); err != nil {
				return err
			}
		}
		return nil
	})
}

func (a *App) cancelOrderMemory(orderID, user string) error {
	if err := a.C.Order.Cancel(orderID, user); err != nil {
		return err
	}
	d, err := a.C.Order.Get(orderID)
	if err != nil {
		return err
	}
	for _, it := range d.Items {
		if err := a.C.Product.RestoreStock(it.Item, it.Quantity); err != nil {
			return err
		}
	}
	return nil
}

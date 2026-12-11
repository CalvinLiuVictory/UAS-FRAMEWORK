// Package order: concept Order. Tidak boleh mengimpor concept lain.
// Pembeli, penjual, dan barang hanya disimpan sebagai ID.
package order

import (
	"database/sql"
	"strings"
	"sync"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

type Status string

const (
	Pending   Status = "PENDING"
	Accepted  Status = "ACCEPTED"
	Ready     Status = "READY"
	Received  Status = "RECEIVED"
	Cancelled Status = "CANCELLED"
)

type PaymentMethod string

const (
	COD         PaymentMethod = "COD"
	TransferSim PaymentMethod = "TRANSFER_SIM"
	QRISSim     PaymentMethod = "QRIS_SIM"
)

// PaymentStatus: Unpaid belum dibayar; Reported pembeli melapor sudah bayar;
// Confirmed penjual mengonfirmasi (COD otomatis saat diterima).
type PaymentStatus string

const (
	Unpaid    PaymentStatus = "UNPAID"
	Reported  PaymentStatus = "REPORTED"
	Confirmed PaymentStatus = "CONFIRMED"
)

type HandoverType string

const (
	MeetingPoint HandoverType = "MEETING_POINT"
	Address      HandoverType = "ADDRESS"
)

type Line struct {
	Item          string
	TitleSnapshot string
	UnitPriceIDR  int
	Quantity      int
}

type Totals struct {
	SubtotalIDR    int
	ServiceFeeIDR  int
	DeliveryFeeIDR int
	TotalIDR       int
}

type Row struct {
	ID            string
	Buyer         string
	Seller        string
	Status        Status
	HandoverType  HandoverType
	HandoverPoint string
	Address       string
	Note          string
	PaymentMethod PaymentMethod
	PaymentStatus PaymentStatus
	Totals
	PlacedAt time.Time
}

type ItemRow struct {
	ID            string
	Order         string
	Item          string
	TitleSnapshot string
	UnitPriceIDR  int
	Quantity      int
}

type HandoverPoint struct {
	ID          string
	Name        string
	Description string
	IsActive    bool
	Group       string
}

type Detail struct {
	Row
	Items []ItemRow
}

// Report: ringkasan admin untuk rentang waktu.
type Report struct {
	OrderCount    int
	TotalIDR      int
	ActiveSellers int
}

// SellerReport: pendapatan dihitung dari subtotal barang (biaya layanan bukan milik penjual).
type SellerReport struct {
	CompletedOrders int
	EarnedIDR       int
	Last30DaysIDR   int
	OpenOrders      int
	PendingIDR      int
}

type Order struct {
	mu     sync.Mutex
	now    func() time.Time
	db     *sql.DB // nil = penyimpanan memori
	orders []*Row
	items  []*ItemRow
	points []*HandoverPoint
}

func New(now func() time.Time) *Order {
	if now == nil {
		now = time.Now
	}
	return &Order{now: now}
}

func isOpen(s Status) bool { return s == Pending || s == Accepted || s == Ready }

func totals(lines []Line, serviceFee, deliveryFee int) (Totals, error) {
	if len(lines) == 0 {
		return Totals{}, errs.New(errs.Invalid, "items tidak boleh kosong")
	}
	sub := 0
	for _, l := range lines {
		if l.UnitPriceIDR <= 0 || l.Quantity < 1 {
			return Totals{}, errs.New(errs.Invalid, "Harga harus > 0 dan quantity >= 1")
		}
		sub += l.UnitPriceIDR * l.Quantity
	}
	if serviceFee < 0 || deliveryFee < 0 {
		return Totals{}, errs.New(errs.Invalid, "Biaya tidak boleh negatif")
	}
	return Totals{SubtotalIDR: sub, ServiceFeeIDR: serviceFee, DeliveryFeeIDR: deliveryFee, TotalIDR: sub + serviceFee + deliveryFee}, nil
}

func (o *Order) need(orderID string) (*Row, error) {
	for _, r := range o.orders {
		if r.ID == orderID {
			return r, nil
		}
	}
	return nil, errs.New(errs.NotFound, "Pesanan tidak ada")
}

func (o *Order) point(pointID string) *HandoverPoint {
	for _, h := range o.points {
		if h.ID == pointID {
			return h
		}
	}
	return nil
}

// Quote: requires items tidak kosong, harga > 0, quantity >= 1, biaya tidak negatif.
func (o *Order) Quote(items []Line, serviceFee, deliveryFee int) (Totals, error) {
	return totals(items, serviceFee, deliveryFee)
}

func requireAddress(address string) error {
	if strings.TrimSpace(address) == "" {
		return errs.New(errs.Invalid, "address wajib untuk pengantaran")
	}
	return nil
}

func validatePlace(buyer, seller string, items []Line, ht HandoverType, pm PaymentMethod, serviceFee, deliveryFee int) (Totals, error) {
	t, err := totals(items, serviceFee, deliveryFee)
	if err != nil {
		return Totals{}, err
	}
	if buyer == seller {
		return Totals{}, errs.New(errs.Invalid, "Pembeli tidak boleh sama dengan penjual")
	}
	if pm != COD && pm != TransferSim && pm != QRISSim {
		return Totals{}, errs.New(errs.Invalid, "paymentMethod tidak valid")
	}
	if ht != MeetingPoint && ht != Address {
		return Totals{}, errs.New(errs.Invalid, "handoverType tidak valid")
	}
	return t, nil
}

// Place: requires input valid, pembeli != penjual, metode bayar dan tipe serah terima valid,
// titik temu aktif (MEETING_POINT) atau alamat tidak kosong (ADDRESS).
// effects: pesanan PENDING dan UNPAID beserta barisnya.
func (o *Order) Place(buyer, seller string, items []Line, ht HandoverType, pointID, address, note string, pm PaymentMethod, serviceFee, deliveryFee int) (string, error) {
	if o.db != nil {
		return o.placeDB(buyer, seller, items, ht, pointID, address, note, pm, serviceFee, deliveryFee)
	}
	t, err := validatePlace(buyer, seller, items, ht, pm, serviceFee, deliveryFee)
	if err != nil {
		return "", err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if ht == MeetingPoint {
		if h := o.point(pointID); h == nil || !h.IsActive {
			return "", errs.New(errs.Invalid, "Titik temu tidak tersedia")
		}
	} else if err := requireAddress(address); err != nil {
		return "", err
	}
	r := &Row{
		ID: id.New(), Buyer: buyer, Seller: seller, Status: Pending, HandoverType: ht,
		Address: address, Note: note, PaymentMethod: pm, PaymentStatus: Unpaid,
		Totals: t, PlacedAt: o.now(),
	}
	if ht == MeetingPoint {
		r.HandoverPoint = pointID
	}
	o.orders = append(o.orders, r)
	for _, l := range items {
		o.items = append(o.items, &ItemRow{ID: id.New(), Order: r.ID, Item: l.Item, TitleSnapshot: l.TitleSnapshot, UnitPriceIDR: l.UnitPriceIDR, Quantity: l.Quantity})
	}
	return r.ID, nil
}

// mutate menerapkan aturan transisi pada satu pesanan secara atomik.
func (o *Order) mutate(orderID string, rule func(*Row) error) error {
	if o.db != nil {
		return o.mutateDB(orderID, rule)
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	r, err := o.need(orderID)
	if err != nil {
		return err
	}
	return rule(r)
}

// Accept: requires penjual pesanan, status PENDING, dan pembayaran CONFIRMED kecuali COD.
func (o *Order) Accept(orderID, seller string) error {
	return o.mutate(orderID, accept(seller))
}

func accept(seller string) func(*Row) error {
	return func(r *Row) error {
		if r.Seller != seller || r.Status != Pending {
			return errs.New(errs.Conflict, "Pesanan tidak bisa diterima")
		}
		if r.PaymentMethod != COD && r.PaymentStatus != Confirmed {
			return errs.New(errs.Conflict, "Pembayaran belum dikonfirmasi")
		}
		r.Status = Accepted
		return nil
	}
}

// MarkReady: requires penjual pesanan dan status ACCEPTED.
func (o *Order) MarkReady(orderID, seller string) error {
	return o.mutate(orderID, markReady(seller))
}

func markReady(seller string) func(*Row) error {
	return func(r *Row) error {
		if r.Seller != seller || r.Status != Accepted {
			return errs.New(errs.Conflict, "Pesanan belum bisa ditandai siap")
		}
		r.Status = Ready
		return nil
	}
}

// MarkReceived: requires pembeli pesanan dan status READY. effects: COD otomatis CONFIRMED.
func (o *Order) MarkReceived(orderID, buyer string) error {
	return o.mutate(orderID, markReceived(buyer))
}

func markReceived(buyer string) func(*Row) error {
	return func(r *Row) error {
		if r.Buyer != buyer || r.Status != Ready {
			return errs.New(errs.Conflict, "Pesanan belum bisa ditandai diterima")
		}
		r.Status = Received
		if r.PaymentMethod == COD {
			r.PaymentStatus = Confirmed
		}
		return nil
	}
}

// ReportPayment: pembeli melapor sudah membayar (transfer atau QRIS simulasi).
// requires pembeli pesanan, bukan COD, status terbuka, dan masih UNPAID.
func (o *Order) ReportPayment(orderID, buyer string) error {
	return o.mutate(orderID, reportPayment(buyer))
}

func reportPayment(buyer string) func(*Row) error {
	return func(r *Row) error {
		if r.Buyer != buyer {
			return errs.New(errs.Forbidden, "Bukan pembeli pesanan ini")
		}
		if r.PaymentMethod == COD {
			return errs.New(errs.Conflict, "Pesanan COD dibayar saat serah terima")
		}
		if !isOpen(r.Status) || r.PaymentStatus != Unpaid {
			return errs.New(errs.Conflict, "Pembayaran tidak bisa dilaporkan")
		}
		r.PaymentStatus = Reported
		return nil
	}
}

// ConfirmPayment: requires penjual pesanan, pembayaran REPORTED, pesanan tidak CANCELLED.
func (o *Order) ConfirmPayment(orderID, seller string) error {
	return o.mutate(orderID, confirmPayment(seller))
}

func confirmPayment(seller string) func(*Row) error {
	return func(r *Row) error {
		if r.Seller != seller {
			return errs.New(errs.Forbidden, "Bukan penjual pesanan ini")
		}
		if r.PaymentStatus != Reported || r.Status == Cancelled {
			return errs.New(errs.Conflict, "Tidak ada pembayaran yang menunggu konfirmasi")
		}
		r.PaymentStatus = Confirmed
		return nil
	}
}

// Cancel: requires aktor adalah pembeli atau penjual, status PENDING atau ACCEPTED.
func (o *Order) Cancel(orderID, actor string) error {
	return o.mutate(orderID, cancel(actor))
}

func cancel(actor string) func(*Row) error {
	return func(r *Row) error {
		if r.Buyer != actor && r.Seller != actor {
			return errs.New(errs.Forbidden, "Bukan pihak pesanan ini")
		}
		if r.Status != Pending && r.Status != Accepted {
			return errs.New(errs.Conflict, "Pesanan tidak bisa dibatalkan")
		}
		r.Status = Cancelled
		return nil
	}
}

// List mengembalikan pesanan milik pengguna sebagai pembeli atau penjual.
func (o *Order) List(user string) []Row {
	if o.db != nil {
		return o.listDB(user)
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	out := []Row{}
	for _, r := range o.orders {
		if r.Buyer == user || r.Seller == user {
			out = append(out, *r)
		}
	}
	return out
}

// Get: requires pesanan ada.
func (o *Order) Get(orderID string) (Detail, error) {
	if o.db != nil {
		return o.getDB(orderID)
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	r, err := o.need(orderID)
	if err != nil {
		return Detail{}, err
	}
	d := Detail{Row: *r, Items: []ItemRow{}}
	for _, it := range o.items {
		if it.Order == orderID {
			d.Items = append(d.Items, *it)
		}
	}
	return d, nil
}

// IsItemReceived: requires item pesanan ada. Benar bila pembeli itu pemilik pesanan berstatus RECEIVED.
func (o *Order) IsItemReceived(orderItemID, buyer string) (bool, error) {
	if o.db != nil {
		return o.isItemReceivedDB(orderItemID, buyer)
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, it := range o.items {
		if it.ID == orderItemID {
			r, err := o.need(it.Order)
			return err == nil && r.Buyer == buyer && r.Status == Received, nil
		}
	}
	return false, errs.New(errs.NotFound, "Item pesanan tidak ada")
}

// AddHandoverPoint: requires name tidak kosong. effects: titik temu aktif.
func (o *Order) AddHandoverPoint(name, description, group string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", errs.New(errs.Invalid, "name wajib")
	}
	if o.db != nil {
		return o.addPointDB(name, description, group)
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	h := &HandoverPoint{ID: id.New(), Name: name, Description: description, IsActive: true, Group: group}
	o.points = append(o.points, h)
	return h.ID, nil
}

// SetHandoverPointActive: requires titik temu ada.
func (o *Order) SetHandoverPointActive(pointID string, active bool) error {
	if o.db != nil {
		return o.setPointActiveDB(pointID, active)
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	h := o.point(pointID)
	if h == nil {
		return errs.New(errs.NotFound, "Titik temu tidak ada")
	}
	h.IsActive = active
	return nil
}

// ListHandoverPoints mengembalikan titik temu aktif pada kelompok (komunitas) tertentu.
func (o *Order) ListHandoverPoints(group string) []HandoverPoint {
	if o.db != nil {
		return o.listPointsDB(group)
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	out := []HandoverPoint{}
	for _, h := range o.points {
		if h.IsActive && h.Group == group {
			out = append(out, *h)
		}
	}
	return out
}

// Summary: requires from <= to. Total hanya menghitung pesanan RECEIVED.
func (o *Order) Summary(from, to time.Time) (Report, error) {
	if from.After(to) {
		return Report{}, errs.New(errs.Invalid, "from harus <= to")
	}
	if o.db != nil {
		return o.summaryDB(from, to)
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	rows := []Row{}
	for _, r := range o.orders {
		if !r.PlacedAt.Before(from) && !r.PlacedAt.After(to) {
			rows = append(rows, *r)
		}
	}
	return report(rows), nil
}

func report(rows []Row) Report {
	rep := Report{OrderCount: len(rows)}
	sellers := map[string]bool{}
	for _, r := range rows {
		sellers[r.Seller] = true
		if r.Status == Received {
			rep.TotalIDR += r.TotalIDR
		}
	}
	rep.ActiveSellers = len(sellers)
	return rep
}

// SellerSummary: pendapatan dari subtotal barang, 30 hari terakhir dari PlacedAt.
func (o *Order) SellerSummary(seller string) SellerReport {
	if o.db != nil {
		return o.sellerSummaryDB(seller)
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	rows := []Row{}
	for _, r := range o.orders {
		if r.Seller == seller {
			rows = append(rows, *r)
		}
	}
	return o.sellerReport(rows)
}

func (o *Order) sellerReport(rows []Row) SellerReport {
	since := o.now().Add(-30 * 24 * time.Hour)
	rep := SellerReport{}
	for _, r := range rows {
		switch {
		case r.Status == Received:
			rep.CompletedOrders++
			rep.EarnedIDR += r.SubtotalIDR
			if !r.PlacedAt.Before(since) {
				rep.Last30DaysIDR += r.SubtotalIDR
			}
		case isOpen(r.Status):
			rep.OpenOrders++
			rep.PendingIDR += r.SubtotalIDR
		}
	}
	return rep
}

// Anonymize (hapus akun): requires tidak ada pesanan terbuka. effects: alamat dan catatan dikosongkan.
func (o *Order) Anonymize(user string) error {
	if o.db != nil {
		return o.anonymizeDB(user)
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, r := range o.orders {
		if (r.Buyer == user || r.Seller == user) && isOpen(r.Status) {
			return errs.New(errs.Conflict, "Masih ada pesanan terbuka")
		}
	}
	for _, r := range o.orders {
		if r.Buyer == user || r.Seller == user {
			r.Address, r.Note = "", ""
		}
	}
	return nil
}

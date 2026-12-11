package api

import (
	"net/http"
	"sort"

	"belio/internal/concepts/order"
	"belio/internal/errs"
	"belio/internal/syncs"
)

const maxQty = 99

func (s *Server) getCart(w http.ResponseWriter, r *http.Request) error {
	type line struct {
		ID        string `json:"id"`
		ItemID    string `json:"itemId"`
		Title     string `json:"title"`
		PriceIDR  int    `json:"priceIdr"`
		Stock     int    `json:"stock"`
		Quantity  int    `json:"quantity"`
		Available bool   `json:"available"`
	}
	lines, err := s.app.C.Cart.Summary(userOf(r))
	if err != nil && errs.CodeOf(err) != errs.NotFound {
		return err
	}
	ids := make([]string, len(lines))
	for i, l := range lines {
		ids[i] = l.Item
	}
	products := map[string]line{}
	for _, p := range s.app.C.Product.GetMany(ids) {
		products[p.ID] = line{Title: p.Title, PriceIDR: p.PriceIDR, Stock: p.Stock, Available: string(p.Status) == "ACTIVE"}
	}
	out := []line{}
	for _, l := range lines {
		p := products[l.Item]
		p.ID, p.ItemID, p.Quantity = l.ID, l.Item, l.Quantity
		out = append(out, p)
	}
	ok(w, out)
	return nil
}

func (s *Server) addCartItem(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		ItemID   string `json:"itemId"`
		Quantity int    `json:"quantity"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.id("itemId", in.ItemID)
	v.intIn("quantity", in.Quantity, 1, maxQty)
	if err := v.done(); err != nil {
		return err
	}
	if err := s.app.AddToCart(sessionOf(r), in.ItemID, in.Quantity); err != nil {
		return err
	}
	created(w, map[string]any{"itemId": in.ItemID, "quantity": in.Quantity})
	return nil
}

func (s *Server) updateCartItem(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Quantity int `json:"quantity"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.intIn("quantity", in.Quantity, 1, maxQty)
	if err := v.done(); err != nil {
		return err
	}
	if err := s.app.C.Cart.UpdateQuantity(id, userOf(r), in.Quantity); err != nil {
		return err
	}
	ok(w, map[string]any{"id": id, "quantity": in.Quantity})
	return nil
}

func (s *Server) removeCartItem(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.app.C.Cart.RemoveItem(id, userOf(r)); err != nil {
		return err
	}
	noContent(w)
	return nil
}

func (s *Server) clearCart(w http.ResponseWriter, r *http.Request) error {
	if err := s.app.C.Cart.Clear(userOf(r)); err != nil && errs.CodeOf(err) != errs.NotFound {
		return err
	}
	noContent(w)
	return nil
}

type handoverIn struct {
	HandoverType string `json:"handoverType"`
}

func (s *Server) quote(w http.ResponseWriter, r *http.Request) error {
	var in handoverIn
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.oneOf("handoverType", in.HandoverType, "MEETING_POINT", "ADDRESS")
	if err := v.done(); err != nil {
		return err
	}
	qs, err := s.app.GetQuote(sessionOf(r), order.HandoverType(in.HandoverType))
	if err != nil {
		return err
	}
	type q struct {
		SellerID       string `json:"sellerId"`
		SubtotalIDR    int    `json:"subtotalIdr"`
		ServiceFeeIDR  int    `json:"serviceFeeIdr"`
		DeliveryFeeIDR int    `json:"deliveryFeeIdr"`
		TotalIDR       int    `json:"totalIdr"`
	}
	out := make([]q, len(qs))
	for i, x := range qs {
		out[i] = q{x.Seller, x.SubtotalIDR, x.ServiceFeeIDR, x.DeliveryFeeIDR, x.TotalIDR}
	}
	ok(w, out)
	return nil
}

func (s *Server) placeOrder(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		HandoverType    string `json:"handoverType"`
		HandoverPointID string `json:"handoverPointId"`
		Address         string `json:"address"`
		Note            string `json:"note"`
		PaymentMethod   string `json:"paymentMethod"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.oneOf("handoverType", in.HandoverType, "MEETING_POINT", "ADDRESS")
	v.oneOf("paymentMethod", in.PaymentMethod, "COD", "TRANSFER_SIM", "QRIS_SIM")
	if in.HandoverPointID != "" {
		v.id("handoverPointId", in.HandoverPointID)
	}
	v.str("address", in.Address, 0, 200)
	v.str("note", in.Note, 0, 300)
	if err := v.done(); err != nil {
		return err
	}
	ids, err := s.app.PlaceOrder(syncs.PlaceArgs{
		Session: sessionOf(r), HandoverType: order.HandoverType(in.HandoverType), HandoverPointID: in.HandoverPointID,
		Address: in.Address, Note: in.Note, PaymentMethod: order.PaymentMethod(in.PaymentMethod),
	})
	if err != nil {
		return err
	}
	created(w, map[string]any{"orderIds": ids})
	return nil
}

func (s *Server) listOrders(w http.ResponseWriter, r *http.Request) error {
	v := &validator{}
	status := v.qStr(r, "status", 20)
	if status != "" {
		v.oneOf("status", status, "PENDING", "ACCEPTED", "READY", "RECEIVED", "CANCELLED")
	}
	page := v.qInt(r, "page", 1, 1, 10000)
	size := v.qInt(r, "pageSize", 20, 1, 50)
	if err := v.done(); err != nil {
		return err
	}
	rows := []order.Row{}
	for _, o := range s.app.C.Order.List(userOf(r)) {
		if status == "" || string(o.Status) == status {
			rows = append(rows, o)
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].PlacedAt.After(rows[j].PlacedAt) })
	total := len(rows)
	out := []orderDTO{}
	for _, o := range paginate(rows, page, size) {
		out = append(out, toOrder(o))
	}
	list(w, out, page, size, total)
	return nil
}

func (s *Server) getOrder(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	d, err := s.app.C.Order.Get(id)
	if err != nil {
		return err
	}
	if u := userOf(r); d.Buyer != u && d.Seller != u {
		return errs.New(errs.NotFound, "Pesanan tidak ada") // bukan pihak pesanan: tidak membocorkan keberadaan
	}
	ok(w, toOrderDetail(d))
	return nil
}

// orderAction membungkus aksi pesanan yang berbentuk f(session, orderID) dan mengembalikan pesanan terbaru.
func (s *Server) orderAction(f func(session, orderID string) error) handlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		id, err := pathID(r, "id")
		if err != nil {
			return err
		}
		if err := f(sessionOf(r), id); err != nil {
			return err
		}
		d, err := s.app.C.Order.Get(id)
		if err != nil {
			return err
		}
		ok(w, toOrderDetail(d))
		return nil
	}
}

func (s *Server) handoverPoints(w http.ResponseWriter, r *http.Request) error {
	pts, err := s.app.ListMeetingPoints(sessionOf(r))
	if err != nil {
		return err
	}
	type pt struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		CommunityID string `json:"communityId"`
	}
	out := make([]pt, len(pts))
	for i, p := range pts {
		out[i] = pt{p.ID, p.Name, p.Description, p.Group}
	}
	ok(w, out)
	return nil
}

func (s *Server) addHandoverPoint(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		CommunityID string `json:"communityId"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.str("name", in.Name, 1, 80)
	v.str("description", in.Description, 0, 200)
	v.id("communityId", in.CommunityID)
	if err := v.done(); err != nil {
		return err
	}
	id, err := s.app.C.Order.AddHandoverPoint(in.Name, in.Description, in.CommunityID)
	if err != nil {
		return err
	}
	created(w, map[string]string{"id": id})
	return nil
}

func (s *Server) setHandoverPointActive(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		IsActive *bool `json:"isActive"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	if in.IsActive == nil {
		v.add("isActive", "wajib diisi")
	}
	if err := v.done(); err != nil {
		return err
	}
	if err := s.app.C.Order.SetHandoverPointActive(id, *in.IsActive); err != nil {
		return err
	}
	noContent(w)
	return nil
}

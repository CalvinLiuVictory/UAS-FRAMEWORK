package api

import (
	"net/http"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/product"
	"belio/internal/errs"
	"belio/internal/syncs"
)

func (s *Server) categories(w http.ResponseWriter, _ *http.Request) error {
	type cat struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	out := []cat{}
	for _, c := range s.app.C.Product.ListCategories() {
		out = append(out, cat{c.ID, c.Name})
	}
	ok(w, out)
	return nil
}

func (s *Server) browse(w http.ResponseWriter, r *http.Request) error {
	v := &validator{}
	q := v.qStr(r, "q", 100)
	category := v.qStr(r, "categoryId", 64)
	community := v.qBool(r, "community")
	verified := v.qBool(r, "verified")
	lo := v.qOptInt(r, "minPriceIdr", 0, 1_000_000_000)
	hi := v.qOptInt(r, "maxPriceIdr", 0, 1_000_000_000)
	page := v.qInt(r, "page", 1, 1, 10000)
	size := v.qInt(r, "pageSize", 20, 1, 50)
	if err := v.done(); err != nil {
		return err
	}
	res, err := s.app.BrowseCatalog(syncs.BrowseArgs{
		Session: sessionOf(r), Query: q, CategoryID: category, CommunityOnly: community, VerifiedOnly: verified,
		MinPriceIDR: lo, MaxPriceIDR: hi, Page: page, PageSize: size,
	})
	if err != nil {
		return err
	}
	promoted := map[string]bool{}
	for _, id := range res.PromotedIDs {
		promoted[id] = true
	}
	out := make([]productDTO, len(res.Products))
	for i, p := range res.Products {
		out[i] = toProduct(p, promoted[p.ID])
	}
	list(w, out, page, size, -1)
	return nil
}

func (s *Server) getProduct(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	p, err := s.app.C.Product.Get(id)
	if err != nil {
		return err
	}
	if p.Status != product.Active {
		// Produk yang diarsipkan atau diturunkan hanya terlihat oleh pemilik dan admin.
		if u := userOf(r); u == "" || (u != p.Seller && roleOf(r) != authentication.Admin) {
			return errs.New(errs.NotFound, "Produk tidak ada")
		}
	}
	ok(w, toProduct(p, s.app.C.Promotion.IsPromoted(id)))
	return nil
}

type productIn struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	PriceIDR    int      `json:"priceIdr"`
	Stock       int      `json:"stock"`
	ImageURL    string   `json:"imageUrl"`
	CategoryIDs []string `json:"categoryIds"`
}

func (in productIn) toInput() (product.Input, error) {
	v := &validator{}
	v.str("title", in.Title, 1, 120)
	v.str("description", in.Description, 0, 2000)
	v.intIn("priceIdr", in.PriceIDR, 1, 1_000_000_000)
	v.intIn("stock", in.Stock, 0, 100_000)
	v.url("imageUrl", in.ImageURL, 500)
	if len(in.CategoryIDs) > 10 {
		v.add("categoryIds", "maksimal 10 kategori")
	}
	for _, c := range in.CategoryIDs {
		v.id("categoryIds", c)
	}
	if err := v.done(); err != nil {
		return product.Input{}, err
	}
	return product.Input{Title: in.Title, Description: in.Description, PriceIDR: in.PriceIDR, Stock: in.Stock, ImageURL: in.ImageURL, CategoryIDs: in.CategoryIDs}, nil
}

func (s *Server) createProduct(w http.ResponseWriter, r *http.Request) error {
	var in productIn
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	input, err := in.toInput()
	if err != nil {
		return err
	}
	id, err := s.app.CreateProduct(sessionOf(r), input)
	if err != nil {
		return err
	}
	created(w, map[string]string{"id": id})
	return nil
}

func (s *Server) updateProduct(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in productIn
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	input, err := in.toInput()
	if err != nil {
		return err
	}
	if err := s.app.UpdateProduct(sessionOf(r), id, input); err != nil {
		return err
	}
	p, err := s.app.C.Product.Get(id)
	if err != nil {
		return err
	}
	ok(w, toProduct(p, s.app.C.Promotion.IsPromoted(id)))
	return nil
}

func (s *Server) productStatusAction(f func(session, id string) error) handlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		id, err := pathID(r, "id")
		if err != nil {
			return err
		}
		if err := f(sessionOf(r), id); err != nil {
			return err
		}
		p, err := s.app.C.Product.Get(id)
		if err != nil {
			return err
		}
		ok(w, toProduct(p, s.app.C.Promotion.IsPromoted(id)))
		return nil
	}
}

func (s *Server) archiveProduct(w http.ResponseWriter, r *http.Request) error {
	return s.productStatusAction(s.app.ArchiveProduct)(w, r)
}

func (s *Server) unarchiveProduct(w http.ResponseWriter, r *http.Request) error {
	return s.productStatusAction(s.app.UnarchiveProduct)(w, r)
}

func (s *Server) sellerProducts(w http.ResponseWriter, r *http.Request) error {
	v := &validator{}
	status := v.qStr(r, "status", 20)
	if status != "" {
		v.oneOf("status", status, "ACTIVE", "ARCHIVED", "TAKEN_DOWN")
	}
	if err := v.done(); err != nil {
		return err
	}
	out := []productDTO{}
	for _, p := range s.app.C.Product.ListBySeller(userOf(r), product.Status(status)) {
		out = append(out, toProduct(p, s.app.C.Promotion.IsPromoted(p.ID)))
	}
	ok(w, out)
	return nil
}

func (s *Server) takeDown(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.str("reason", in.Reason, 1, 300)
	if err := v.done(); err != nil {
		return err
	}
	if err := s.app.TakeDownProduct(sessionOf(r), id, in.Reason); err != nil {
		return err
	}
	noContent(w)
	return nil
}

func (s *Server) productReviews(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	out := []reviewDTO{}
	for _, rv := range s.app.C.Review.List(id) {
		out = append(out, toReview(rv))
	}
	ok(w, out)
	return nil
}

func (s *Server) addReview(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		OrderItemID string `json:"orderItemId"`
		ProductID   string `json:"productId"`
		Rating      int    `json:"rating"`
		Comment     string `json:"comment"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.id("orderItemId", in.OrderItemID)
	v.id("productId", in.ProductID)
	v.intIn("rating", in.Rating, 1, 5)
	v.str("comment", in.Comment, 0, 1000)
	if err := v.done(); err != nil {
		return err
	}
	id, err := s.app.AddReview(sessionOf(r), in.OrderItemID, in.ProductID, in.Rating, in.Comment)
	if err != nil {
		return err
	}
	created(w, map[string]string{"id": id})
	return nil
}

func (s *Server) removeReview(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.app.C.Review.Remove(id); err != nil {
		return err
	}
	noContent(w)
	return nil
}

func (s *Server) sellerReviews(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.app.SellerReviews(sessionOf(r))
	if err != nil {
		return err
	}
	type dto struct {
		reviewDTO
		ProductTitle string `json:"productTitle"`
	}
	out := make([]dto, len(rows))
	for i, rv := range rows {
		out[i] = dto{reviewDTO{rv.ID, rv.ProductID, rv.Rating, rv.Comment, rv.Reply, rv.RepliedAt, rv.CreatedAt}, rv.ProductTitle}
	}
	ok(w, out)
	return nil
}

func (s *Server) replyToReview(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Text string `json:"text"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.str("text", in.Text, 1, 500)
	if err := v.done(); err != nil {
		return err
	}
	if err := s.app.ReplyToReview(sessionOf(r), id, in.Text); err != nil {
		return err
	}
	noContent(w)
	return nil
}

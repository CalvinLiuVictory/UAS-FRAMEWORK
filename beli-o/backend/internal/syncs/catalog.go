package syncs

import (
	"belio/internal/concepts/authentication"
	"belio/internal/concepts/product"
	"belio/internal/concepts/sellerverification"
	"belio/internal/errs"
)

type BrowseArgs struct {
	Session       string // kosong berarti tamu
	Query         string
	CategoryID    string
	CommunityOnly bool
	VerifiedOnly  bool
	MinPriceIDR   *int
	MaxPriceIDR   *int
	Page          int
	PageSize      int
}

type BrowseResult struct {
	Products    []product.Row
	PromotedIDs []string
}

// BrowseCatalog (S3, S4, gabungan keduanya, dan S5 label promosi).
func (a *App) BrowseCatalog(args BrowseArgs) (BrowseResult, error) {
	filter := false
	var sellers []string
	if args.CommunityOnly {
		if args.Session == "" {
			return BrowseResult{}, errs.New(errs.Unauthenticated, "Filter komunitas butuh login")
		}
		user, err := a.UserOf(args.Session)
		if err != nil {
			return BrowseResult{}, err
		}
		sellers, filter = a.C.Community.FellowMembers(user), true
	}
	if args.VerifiedOnly {
		approved := map[string]bool{}
		var list []string
		for _, v := range a.C.Verification.List(sellerverification.Approved) {
			if !approved[v.Seller] {
				approved[v.Seller] = true
				list = append(list, v.Seller)
			}
		}
		if filter {
			var both []string
			for _, s := range sellers {
				if approved[s] {
					both = append(both, s)
				}
			}
			sellers = both
		} else {
			sellers, filter = list, true
		}
	}
	products, err := a.C.Product.ListSearchFilter(product.SearchArgs{
		Query: args.Query, CategoryID: args.CategoryID, FilterBySeller: filter, SellerIDs: sellers,
		MinPriceIDR: args.MinPriceIDR, MaxPriceIDR: args.MaxPriceIDR, Page: args.Page, PageSize: args.PageSize,
	})
	if err != nil {
		return BrowseResult{}, err
	}
	ids := make([]string, len(products))
	for i, p := range products {
		ids[i] = p.ID
	}
	return BrowseResult{Products: products, PromotedIDs: a.C.Promotion.PromotedAmong(ids)}, nil
}

// CreateProduct: hanya SELLER.
func (a *App) CreateProduct(session string, in product.Input) (string, error) {
	seller, err := a.AsRole(session, authentication.Seller)
	if err != nil {
		return "", err
	}
	return a.C.Product.Create(seller, in)
}

// UpdateProduct (S15): hanya SELLER pemilik.
func (a *App) UpdateProduct(session, productID string, in product.Input) error {
	seller, err := a.AsRole(session, authentication.Seller)
	if err != nil {
		return err
	}
	return a.C.Product.Update(productID, seller, in)
}

func (a *App) ArchiveProduct(session, productID string) error {
	seller, err := a.AsRole(session, authentication.Seller)
	if err != nil {
		return err
	}
	return a.C.Product.Archive(productID, seller)
}

func (a *App) UnarchiveProduct(session, productID string) error {
	seller, err := a.AsRole(session, authentication.Seller)
	if err != nil {
		return err
	}
	return a.C.Product.Unarchive(productID, seller)
}

// TakeDownProduct (S19, dengan cascade S20): hanya ADMIN. Promosi produk itu berakhir.
func (a *App) TakeDownProduct(session, productID, reason string) error {
	if _, err := a.AsRole(session, authentication.Admin); err != nil {
		return err
	}
	if err := a.C.Product.TakeDown(productID, reason); err != nil {
		return err
	}
	a.C.Promotion.CancelForListing(productID)
	return nil
}

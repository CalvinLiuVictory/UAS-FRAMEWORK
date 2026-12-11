package api

import (
	"net/url"
	"time"

	"belio/internal/concepts/notification"
	"belio/internal/concepts/order"
	"belio/internal/concepts/product"
	"belio/internal/concepts/promotion"
	"belio/internal/concepts/review"
	"belio/internal/concepts/sellerverification"
	"belio/internal/syncs"
)

func parseHTTPURL(s string) (string, error) {
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", err
	}
	return u.String(), nil
}

type productDTO struct {
	ID          string    `json:"id"`
	SellerID    string    `json:"sellerId"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	PriceIDR    int       `json:"priceIdr"`
	Stock       int       `json:"stock"`
	ImageURL    string    `json:"imageUrl"`
	Status      string    `json:"status"`
	CategoryIDs []string  `json:"categoryIds"`
	Promoted    bool      `json:"promoted"`
	CreatedAt   time.Time `json:"createdAt"`

	TakedownReason string `json:"takedownReason,omitempty"`
}

func toProduct(p product.Row, promoted bool) productDTO {
	cats := p.CategoryIDs
	if cats == nil {
		cats = []string{}
	}
	return productDTO{p.ID, p.Seller, p.Title, p.Description, p.PriceIDR, p.Stock, p.ImageURL, string(p.Status), cats, promoted, p.CreatedAt, p.TakedownReason}
}

type orderItemDTO struct {
	ID           string `json:"id"`
	ItemID       string `json:"itemId"`
	Title        string `json:"title"`
	UnitPriceIDR int    `json:"unitPriceIdr"`
	Quantity     int    `json:"quantity"`
}

type orderDTO struct {
	ID             string         `json:"id"`
	BuyerID        string         `json:"buyerId"`
	SellerID       string         `json:"sellerId"`
	Status         string         `json:"status"`
	HandoverType   string         `json:"handoverType"`
	HandoverPoint  string         `json:"handoverPointId,omitempty"`
	Address        string         `json:"address,omitempty"`
	Note           string         `json:"note,omitempty"`
	PaymentMethod  string         `json:"paymentMethod"`
	PaymentStatus  string         `json:"paymentStatus"`
	SubtotalIDR    int            `json:"subtotalIdr"`
	ServiceFeeIDR  int            `json:"serviceFeeIdr"`
	DeliveryFeeIDR int            `json:"deliveryFeeIdr"`
	TotalIDR       int            `json:"totalIdr"`
	PlacedAt       time.Time      `json:"placedAt"`
	Items          []orderItemDTO `json:"items,omitempty"`
}

func toOrder(o order.Row) orderDTO {
	return orderDTO{ID: o.ID, BuyerID: o.Buyer, SellerID: o.Seller, Status: string(o.Status), HandoverType: string(o.HandoverType),
		HandoverPoint: o.HandoverPoint, Address: o.Address, Note: o.Note, PaymentMethod: string(o.PaymentMethod), PaymentStatus: string(o.PaymentStatus),
		SubtotalIDR: o.SubtotalIDR, ServiceFeeIDR: o.ServiceFeeIDR, DeliveryFeeIDR: o.DeliveryFeeIDR, TotalIDR: o.TotalIDR, PlacedAt: o.PlacedAt}
}

func toOrderDetail(d order.Detail) orderDTO {
	out := toOrder(d.Row)
	out.Items = make([]orderItemDTO, len(d.Items))
	for i, it := range d.Items {
		out.Items[i] = orderItemDTO{it.ID, it.Item, it.TitleSnapshot, it.UnitPriceIDR, it.Quantity}
	}
	return out
}

type reviewDTO struct {
	ID        string     `json:"id"`
	ProductID string     `json:"productId"`
	Rating    int        `json:"rating"`
	Comment   string     `json:"comment"`
	Reply     string     `json:"reply,omitempty"`
	RepliedAt *time.Time `json:"repliedAt,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
}

func toReview(r review.Review) reviewDTO {
	return reviewDTO{r.ID, r.Product, r.Rating, r.Comment, r.Reply, r.RepliedAt, r.CreatedAt}
}

type notificationDTO struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"`
	OrderID   string     `json:"orderId"`
	ReadAt    *time.Time `json:"readAt"`
	CreatedAt time.Time  `json:"createdAt"`
}

func toNotification(n notification.Notification) notificationDTO {
	return notificationDTO{n.ID, string(n.Kind), n.OrderID, n.ReadAt, n.CreatedAt}
}

type promotionDTO struct {
	ID          string    `json:"id"`
	ListingID   string    `json:"listingId"`
	Status      string    `json:"status"`
	SmallSeller bool      `json:"smallSeller"`
	StartsAt    time.Time `json:"startsAt"`
	EndsAt      time.Time `json:"endsAt"`
}

func toPromotion(p promotion.Promotion) promotionDTO {
	return promotionDTO{p.ID, p.Listing, string(p.Status), p.SmallSeller, p.StartsAt, p.EndsAt}
}

type verificationDTO struct {
	ID              string     `json:"id"`
	SellerID        string     `json:"sellerId"`
	SellerName      string     `json:"sellerName"`
	SellerEmail     string     `json:"sellerEmail"`
	Status          string     `json:"status"`
	EvidenceURL     string     `json:"evidenceUrl"`
	RejectionReason string     `json:"rejectionReason,omitempty"`
	SubmittedAt     time.Time  `json:"submittedAt"`
	ReviewedAt      *time.Time `json:"reviewedAt,omitempty"`
}

func toVerification(v sellerverification.Request) verificationDTO {
	return verificationDTO{
		ID: v.ID, SellerID: v.Seller, Status: string(v.Status), EvidenceURL: v.EvidenceURL,
		RejectionReason: v.RejectionReason, SubmittedAt: v.SubmittedAt, ReviewedAt: v.ReviewedAt,
	}
}

type ratingDTO struct {
	Avg   float64 `json:"avg"`
	Count int     `json:"count"`
}

type productStatDTO struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Status   string    `json:"status"`
	Stock    int       `json:"stock"`
	PriceIDR int       `json:"priceIdr"`
	Rating   ratingDTO `json:"rating"`
}

type statsDTO struct {
	CompletedOrders int              `json:"completedOrders"`
	EarnedIDR       int              `json:"earnedIdr"`
	Last30DaysIDR   int              `json:"last30DaysIdr"`
	OpenOrders      int              `json:"openOrders"`
	PendingIDR      int              `json:"pendingIdr"`
	Rating          ratingDTO        `json:"rating"`
	Products        []productStatDTO `json:"products"`
}

func toStats(s syncs.SellerStats) statsDTO {
	out := statsDTO{
		CompletedOrders: s.CompletedOrders, EarnedIDR: s.EarnedIDR, Last30DaysIDR: s.Last30DaysIDR,
		OpenOrders: s.OpenOrders, PendingIDR: s.PendingIDR,
		Rating: ratingDTO{s.Rating.Avg, s.Rating.Count}, Products: []productStatDTO{},
	}
	for _, p := range s.Products {
		out.Products = append(out.Products, productStatDTO{p.ID, p.Title, string(p.Status), p.Stock, p.PriceIDR, ratingDTO{p.Rating.Avg, p.Rating.Count}})
	}
	return out
}

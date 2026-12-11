package syncs

import (
	"strings"

	"belio/internal/concepts/cart"
	"belio/internal/concepts/order"
	"belio/internal/concepts/product"
)

// DomainOf mengambil domain email dalam huruf kecil ("" bila tidak ada).
func DomainOf(email string) string {
	_, d, ok := strings.Cut(email, "@")
	if !ok {
		return ""
	}
	return strings.ToLower(d)
}

func isOpen(s order.Status) bool {
	return s == order.Pending || s == order.Accepted || s == order.Ready
}

type sellerGroup struct {
	Seller string
	Lines  []order.Line
}

// groupBySeller membuat satu kelompok per penjual (urutan kemunculan),
// dengan snapshot judul dan harga dari Product.
func groupBySeller(lines []cart.Line, products []product.Row) []sellerGroup {
	byID := map[string]product.Row{}
	for _, p := range products {
		byID[p.ID] = p
	}
	var groups []sellerGroup
	index := map[string]int{}
	for _, l := range lines {
		p, ok := byID[l.Item]
		if !ok {
			continue
		}
		i, seen := index[p.Seller]
		if !seen {
			groups = append(groups, sellerGroup{Seller: p.Seller})
			i = len(groups) - 1
			index[p.Seller] = i
		}
		groups[i].Lines = append(groups[i].Lines, order.Line{Item: p.ID, TitleSnapshot: p.Title, UnitPriceIDR: p.PriceIDR, Quantity: l.Quantity})
	}
	return groups
}

// HistoryItem adalah satu barang yang pernah dibeli.
type HistoryItem struct {
	Item     string
	Quantity int
}

// MostBoughtCategory: kategori paling banyak dibeli (dibobot jumlah). Seri: ID terkecil. "" bila tidak ada.
func MostBoughtCategory(history []HistoryItem, products []product.Row) string {
	byID := map[string]product.Row{}
	for _, p := range products {
		byID[p.ID] = p
	}
	score := map[string]int{}
	for _, h := range history {
		for _, c := range byID[h.Item].CategoryIDs {
			score[c] += h.Quantity
		}
	}
	best, bestScore := "", 0
	for c, s := range score {
		if s > bestScore || (s == bestScore && c < best) {
			best, bestScore = c, s
		}
	}
	return best
}

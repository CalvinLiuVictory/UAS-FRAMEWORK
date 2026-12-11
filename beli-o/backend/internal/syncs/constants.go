package syncs

import "belio/internal/concepts/order"

// Nilai konstanta B5.
const (
	ServiceFeeIDR        = 1250
	MeetingPointFeeIDR   = 0
	AddressFeeIDR        = 10000 // perkiraan
	SmallSellerMaxOrders = 50    // asumsi tim
)

// FeeFor mengembalikan biaya pengantaran menurut tipe serah terima.
func FeeFor(ht order.HandoverType) int {
	if ht == order.MeetingPoint {
		return MeetingPointFeeIDR
	}
	return AddressFeeIDR
}

// IsSmallSeller: penjual kecil bila pesanan selesai kurang dari batas.
func IsSmallSeller(completedOrders int) bool { return completedOrders < SmallSellerMaxOrders }

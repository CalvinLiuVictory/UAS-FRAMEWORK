// Package notification: concept Notification. Teks tampil dibuat UI dari Kind.
package notification

import (
	"sort"
	"strings"
	"sync"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

type Kind string

const (
	OrderPlaced      Kind = "ORDER_PLACED"
	OrderAccepted    Kind = "ORDER_ACCEPTED"
	OrderReady       Kind = "ORDER_READY"
	OrderReceived    Kind = "ORDER_RECEIVED"
	OrderCancelled   Kind = "ORDER_CANCELLED"
	PaymentReported  Kind = "PAYMENT_REPORTED"
	PaymentConfirmed Kind = "PAYMENT_CONFIRMED"
)

type Notification struct {
	ID, User  string
	Kind      Kind
	OrderID   string
	ReadAt    *time.Time
	CreatedAt time.Time
}

type Store struct {
	mu   sync.Mutex
	now  func() time.Time
	rows []*Notification
}

func New(now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{now: now}
}

func (s *Store) mine(user string) []*Notification {
	out := []*Notification{}
	for _, n := range s.rows {
		if n.User == user {
			out = append(out, n)
		}
	}
	return out
}

// Notify: requires user tidak kosong.
func (s *Store) Notify(user string, kind Kind, orderID string) (string, error) {
	if strings.TrimSpace(user) == "" {
		return "", errs.New(errs.Invalid, "user wajib")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	n := &Notification{ID: id.New(), User: user, Kind: kind, OrderID: orderID, CreatedAt: s.now()}
	s.rows = append(s.rows, n)
	return n.ID, nil
}

// List: terbaru dulu (waktu sama: yang dibuat belakangan lebih dulu), paling banyak limit (default 30).
func (s *Store) List(user string, limit int) []Notification {
	if limit <= 0 {
		limit = 30
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.mine(user)
	out := make([]Notification, 0, len(m))
	for i := len(m) - 1; i >= 0; i-- {
		out = append(out, *m[i])
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].CreatedAt.After(out[b].CreatedAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func (s *Store) UnreadCount(user string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, x := range s.mine(user) {
		if x.ReadAt == nil {
			n++
		}
	}
	return n
}

// MarkRead: requires notifikasi ada dan milik pengguna.
func (s *Store) MarkRead(notificationID, user string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, n := range s.rows {
		if n.ID == notificationID && n.User == user {
			if n.ReadAt == nil {
				t := s.now()
				n.ReadAt = &t
			}
			return nil
		}
	}
	return errs.New(errs.NotFound, "Notifikasi tidak ada")
}

func (s *Store) MarkAllRead(user string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.now()
	for _, n := range s.mine(user) {
		if n.ReadAt == nil {
			tt := t
			n.ReadAt = &tt
		}
	}
}

func (s *Store) RemoveByUser(user string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.rows[:0]
	for _, n := range s.rows {
		if n.User != user {
			out = append(out, n)
		}
	}
	s.rows = out
}

// Package promotion: concept Promotion, yang sekarang juga memegang preferensi promosi
// pengguna (hasil penggabungan concept Preference). Tujuan: penjual mempromosikan listing
// dalam slot terbatas, dan pengguna mengatur bagaimana promosi sampai kepada mereka.
// Tidak boleh mengimpor concept lain.
package promotion

import (
	"math"
	"sync"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

type Status string

const (
	Active    Status = "ACTIVE"
	Cancelled Status = "CANCELLED"
	Expired   Status = "EXPIRED"
)

type Promotion struct {
	ID, Listing, Seller string
	SmallSeller         bool
	StartsAt, EndsAt    time.Time
	Status              Status
}

type Setting struct {
	TotalSlots              int
	SmallSellerSharePercent int
	UpdatedAt               time.Time
}

type Frequency string

const (
	Off        Frequency = "OFF"
	Weekly     Frequency = "WEEKLY"
	EveryPromo Frequency = "EVERY_PROMO"
)

type Preferences struct {
	PersonalizationEnabled     bool
	PromoNotificationFrequency Frequency
	UpdatedAt                  time.Time
}

type Options struct {
	Now                     func() time.Time
	TotalSlots              int // default 10
	SmallSellerSharePercent int // default 30
}

type Store struct {
	mu      sync.Mutex
	now     func() time.Time
	setting Setting
	promos  []*Promotion
	prefs   map[string]*Preferences
}

func New(o Options) *Store {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.TotalSlots == 0 {
		o.TotalSlots = 10
	}
	if o.SmallSellerSharePercent == 0 {
		o.SmallSellerSharePercent = 30
	}
	return &Store{now: o.Now, setting: Setting{TotalSlots: o.TotalSlots, SmallSellerSharePercent: o.SmallSellerSharePercent, UpdatedAt: o.Now()}, prefs: map[string]*Preferences{}}
}

func (s *Store) active() []*Promotion {
	out := []*Promotion{}
	for _, p := range s.promos {
		if p.Status == Active {
			out = append(out, p)
		}
	}
	return out
}

func (s *Store) promoted(listing string) bool {
	n := s.now()
	for _, p := range s.active() {
		if p.Listing == listing && !p.StartsAt.After(n) && !n.After(p.EndsAt) {
			return true
		}
	}
	return false
}

// Apply: requires durasi >= 1 hari, listing belum aktif, slot tersedia, dan (untuk penjual
// non-kecil) slot yang dicadangkan bagi penjual kecil tidak terpakai.
func (s *Store) Apply(seller, listing string, durationDays int, isSmallSeller bool) (string, error) {
	if durationDays < 1 {
		return "", errs.New(errs.Invalid, "durationDays minimal 1")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	act := s.active()
	for _, p := range act {
		if p.Listing == listing {
			return "", errs.New(errs.Conflict, "Listing sudah dipromosikan")
		}
	}
	if len(act) >= s.setting.TotalSlots {
		return "", errs.New(errs.Conflict, "Slot promosi penuh")
	}
	if !isSmallSeller {
		reserved := int(math.Ceil(float64(s.setting.TotalSlots*s.setting.SmallSellerSharePercent) / 100))
		big := 0
		for _, p := range act {
			if !p.SmallSeller {
				big++
			}
		}
		if big >= s.setting.TotalSlots-reserved {
			return "", errs.New(errs.Conflict, "Slot untuk penjual non-kecil penuh")
		}
	}
	start := s.now()
	p := &Promotion{ID: id.New(), Listing: listing, Seller: seller, SmallSeller: isSmallSeller, StartsAt: start, EndsAt: start.Add(time.Duration(durationDays) * 24 * time.Hour), Status: Active}
	s.promos = append(s.promos, p)
	return p.ID, nil
}

func (s *Store) ListBySeller(seller string) []Promotion {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Promotion{}
	for _, p := range s.promos {
		if p.Seller == seller {
			out = append(out, *p)
		}
	}
	return out
}

// Cancel: requires promosi ada, milik penjual, dan masih ACTIVE.
func (s *Store) Cancel(promotionID, seller string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.promos {
		if p.ID != promotionID {
			continue
		}
		if p.Seller != seller {
			return errs.New(errs.Forbidden, "Bukan promosi milik penjual")
		}
		if p.Status != Active {
			return errs.New(errs.Conflict, "Promosi tidak aktif")
		}
		p.Status = Cancelled
		return nil
	}
	return errs.New(errs.NotFound, "Promosi tidak ada")
}

func (s *Store) CancelForListing(listing string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.active() {
		if p.Listing == listing {
			p.Status = Cancelled
		}
	}
}

// ExpireDue: mengubah promosi ACTIVE yang sudah lewat masa berlaku menjadi EXPIRED.
func (s *Store) ExpireDue() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, c := s.now(), 0
	for _, p := range s.active() {
		if p.EndsAt.Before(n) {
			p.Status = Expired
			c++
		}
	}
	return c
}

// SetSmallSellerShare: requires 0..100.
func (s *Store) SetSmallSellerShare(percent int) error {
	if percent < 0 || percent > 100 {
		return errs.New(errs.Invalid, "percent harus 0 sampai 100")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.setting.SmallSellerSharePercent, s.setting.UpdatedAt = percent, s.now()
	return nil
}

// SetTotalSlots: requires slots >= 0.
func (s *Store) SetTotalSlots(slots int) error {
	if slots < 0 {
		return errs.New(errs.Invalid, "slots minimal 0")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.setting.TotalSlots, s.setting.UpdatedAt = slots, s.now()
	return nil
}

func (s *Store) GetSetting() Setting { s.mu.Lock(); defer s.mu.Unlock(); return s.setting }

func (s *Store) IsPromoted(listing string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.promoted(listing)
}

func (s *Store) PromotedAmong(listings []string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []string{}
	for _, l := range listings {
		if s.promoted(l) {
			out = append(out, l)
		}
	}
	return out
}

// --- Preferensi pengguna (dulu concept Preference) ---

func (s *Store) needPrefs(user string) (*Preferences, error) {
	p := s.prefs[user]
	if p == nil {
		return nil, errs.New(errs.NotFound, "Preferensi tidak ada")
	}
	return p, nil
}

// InitializePreferences: requires belum ada. Default: opt-out (personalisasi mati, notifikasi OFF).
func (s *Store) InitializePreferences(user string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.prefs[user] != nil {
		return errs.New(errs.Conflict, "Preferensi sudah ada")
	}
	s.prefs[user] = &Preferences{PromoNotificationFrequency: Off, UpdatedAt: s.now()}
	return nil
}

// SetPersonalization: requires preferensi ada.
func (s *Store) SetPersonalization(user string, enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.needPrefs(user)
	if err != nil {
		return err
	}
	p.PersonalizationEnabled, p.UpdatedAt = enabled, s.now()
	return nil
}

// SetNotificationFrequency: requires preferensi ada dan frekuensi valid.
func (s *Store) SetNotificationFrequency(user string, f Frequency) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.needPrefs(user)
	if err != nil {
		return err
	}
	if f != Off && f != Weekly && f != EveryPromo {
		return errs.New(errs.Invalid, "Frekuensi tidak valid")
	}
	p.PromoNotificationFrequency, p.UpdatedAt = f, s.now()
	return nil
}

// GetPreferences: requires preferensi ada.
func (s *Store) GetPreferences(user string) (Preferences, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.needPrefs(user)
	if err != nil {
		return Preferences{}, err
	}
	return *p, nil
}

func (s *Store) RemovePreferences(user string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.prefs, user)
}

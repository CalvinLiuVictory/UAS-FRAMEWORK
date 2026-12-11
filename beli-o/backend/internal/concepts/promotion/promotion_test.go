package promotion

import (
	"testing"
	"time"

	"belio/internal/errs"
)

func want(t *testing.T, err error, code errs.Code) {
	t.Helper()
	if errs.CodeOf(err) != code {
		t.Fatalf("galat = %v, ingin kode %q", err, code)
	}
}

var base = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func fixed() func() time.Time { return func() time.Time { return base } }

func TestApply(t *testing.T) {
	t.Run("requires_duration_at_least_1_day", func(t *testing.T) {
		s := New(Options{Now: fixed()})
		_, err := s.Apply("s", "l1", 0, true)
		want(t, err, errs.Invalid)
	})
	t.Run("requires_listing_not_already_promoted", func(t *testing.T) {
		s := New(Options{Now: fixed(), TotalSlots: 5})
		_, err := s.Apply("s", "l1", 1, true)
		want(t, err, "")
		_, err = s.Apply("s", "l1", 1, true)
		want(t, err, errs.Conflict)
	})
	t.Run("requires_free_slot_and_cancel_frees_it", func(t *testing.T) {
		s := New(Options{Now: fixed(), TotalSlots: 1})
		id, _ := s.Apply("s", "l1", 1, true)
		_, err := s.Apply("s", "l2", 1, true)
		want(t, err, errs.Conflict)
		want(t, s.Cancel(id, "s"), "")
		_, err = s.Apply("s", "l2", 1, true)
		want(t, err, "")
	})
	t.Run("requires_reserved_share_for_small_sellers", func(t *testing.T) {
		s := New(Options{Now: fixed(), TotalSlots: 4, SmallSellerSharePercent: 50})
		for _, l := range []string{"l1", "l2"} {
			_, err := s.Apply("s", l, 1, false)
			want(t, err, "")
		}
		_, err := s.Apply("s", "l3", 1, false)
		want(t, err, errs.Conflict)
		_, err = s.Apply("k", "l3", 1, true)
		want(t, err, "")
	})
}

func TestCancelExpire(t *testing.T) {
	now := base
	s := New(Options{Now: func() time.Time { return now }})
	id, _ := s.Apply("s", "l1", 1, true)
	t.Run("cancel_requires_exists_owner_and_active", func(t *testing.T) {
		want(t, s.Cancel("zz", "s"), errs.NotFound)
		want(t, s.Cancel(id, "lain"), errs.Forbidden)
		want(t, s.Cancel(id, "s"), "")
		want(t, s.Cancel(id, "s"), errs.Conflict)
	})
	t.Run("cancelForListing_effects", func(t *testing.T) {
		_, _ = s.Apply("s", "l2", 1, true)
		s.CancelForListing("l2")
		if s.IsPromoted("l2") {
			t.Fatal("masih dipromosikan")
		}
	})
	t.Run("expireDue_effects_only_past_end_and_frees_listing", func(t *testing.T) {
		_, _ = s.Apply("s", "l3", 1, true)
		if s.ExpireDue() != 0 {
			t.Fatal("belum waktunya kedaluwarsa")
		}
		now = base.Add(48 * time.Hour)
		if s.ExpireDue() != 1 || s.ExpireDue() != 0 {
			t.Fatal("expireDue salah hitung")
		}
		_, err := s.Apply("s", "l3", 1, true)
		want(t, err, "")
	})
	t.Run("listBySeller_and_promotedAmong", func(t *testing.T) {
		if len(s.ListBySeller("s")) == 0 || len(s.ListBySeller("lain")) != 0 {
			t.Fatal("listBySeller salah")
		}
		if got := s.PromotedAmong([]string{"l3", "zz"}); len(got) != 1 || got[0] != "l3" {
			t.Fatalf("promotedAmong = %v", got)
		}
	})
}

func TestSettings(t *testing.T) {
	s := New(Options{Now: fixed()})
	t.Run("requires_valid_ranges", func(t *testing.T) {
		want(t, s.SetSmallSellerShare(101), errs.Invalid)
		want(t, s.SetSmallSellerShare(-1), errs.Invalid)
		want(t, s.SetTotalSlots(-1), errs.Invalid)
	})
	t.Run("effects_updates_setting", func(t *testing.T) {
		want(t, s.SetSmallSellerShare(20), "")
		want(t, s.SetTotalSlots(3), "")
		if g := s.GetSetting(); g.TotalSlots != 3 || g.SmallSellerSharePercent != 20 {
			t.Fatalf("setting = %+v", g)
		}
	})
}

// Preferensi pengguna (digabung dari concept Preference).
func TestPreferences(t *testing.T) {
	now := base
	s := New(Options{Now: func() time.Time { return now }})
	t.Run("initialize_effects_defaults_are_opt_out", func(t *testing.T) {
		want(t, s.InitializePreferences("u"), "")
		p, _ := s.GetPreferences("u")
		if p.PersonalizationEnabled || p.PromoNotificationFrequency != Off {
			t.Fatalf("p = %+v", p)
		}
	})
	t.Run("initialize_requires_not_yet_exists", func(t *testing.T) { want(t, s.InitializePreferences("u"), errs.Conflict) })
	t.Run("setters_require_preferences_exist", func(t *testing.T) {
		want(t, s.SetPersonalization("x", true), errs.NotFound)
		want(t, s.SetNotificationFrequency("x", Weekly), errs.NotFound)
		_, err := s.GetPreferences("x")
		want(t, err, errs.NotFound)
	})
	t.Run("setNotificationFrequency_requires_valid_value", func(t *testing.T) {
		for _, f := range []Frequency{Off, Weekly, EveryPromo} {
			want(t, s.SetNotificationFrequency("u", f), "")
		}
		want(t, s.SetNotificationFrequency("u", "DAILY"), errs.Invalid)
	})
	t.Run("setPersonalization_effects_toggles_and_updates_time", func(t *testing.T) {
		now = base.Add(time.Hour)
		want(t, s.SetPersonalization("u", true), "")
		p, _ := s.GetPreferences("u")
		if !p.PersonalizationEnabled || !p.UpdatedAt.Equal(now) {
			t.Fatalf("p = %+v", p)
		}
	})
	t.Run("removePreferences_effects_idempotent", func(t *testing.T) {
		s.RemovePreferences("u")
		s.RemovePreferences("u")
		_, err := s.GetPreferences("u")
		want(t, err, errs.NotFound)
	})
}

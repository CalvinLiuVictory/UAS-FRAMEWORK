package review

import (
	"reflect"
	"strings"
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

func ticking() func() time.Time {
	t := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return func() time.Time { t = t.Add(time.Second); return t }
}

func TestAdd(t *testing.T) {
	t.Run("requires_rating_1_to_5", func(t *testing.T) {
		s := New(nil)
		for _, r := range []int{0, 6, -1} {
			_, err := s.Add("b", "o", "p", r, "")
			want(t, err, errs.Invalid)
		}
		for i, r := range []int{1, 5} {
			_, err := s.Add("b", string(rune('a'+i)), "p", r, "")
			want(t, err, "")
		}
	})
	t.Run("requires_item_not_yet_reviewed", func(t *testing.T) {
		s := New(nil)
		_, _ = s.Add("b", "o", "p", 4, "")
		_, err := s.Add("b2", "o", "p", 5, "")
		want(t, err, errs.Conflict)
	})
}

func TestReply(t *testing.T) {
	s := New(ticking())
	id, _ := s.Add("b", "o", "p", 5, "bagus")
	t.Run("requires_review_exists", func(t *testing.T) { want(t, s.Reply("zz", "halo"), errs.NotFound) })
	t.Run("requires_text_1_to_500_chars", func(t *testing.T) {
		want(t, s.Reply(id, "   "), errs.Invalid)
		want(t, s.Reply(id, strings.Repeat("x", 501)), errs.Invalid)
		want(t, s.Reply(id, strings.Repeat("x", 500)), "")
	})
	t.Run("effects_trims_replaces_and_sets_time", func(t *testing.T) {
		want(t, s.Reply(id, "  terima kasih "), "")
		r, _ := s.Get(id)
		if r.Reply != "terima kasih" || r.RepliedAt == nil {
			t.Fatalf("review = %+v", r)
		}
		want(t, s.Reply(id, "sama-sama"), "")
		if r, _ = s.Get(id); r.Reply != "sama-sama" {
			t.Fatal("balasan tidak diganti")
		}
	})
}

func TestGetListRemove(t *testing.T) {
	s := New(ticking())
	a, _ := s.Add("b1", "o1", "p1", 5, "")
	b, _ := s.Add("b2", "o2", "p2", 4, "")
	_, _ = s.Add("b3", "o3", "p3", 3, "")
	t.Run("get_requires_review_exists", func(t *testing.T) {
		_, err := s.Get("zz")
		want(t, err, errs.NotFound)
	})
	t.Run("listByProducts_newest_first_and_filtered", func(t *testing.T) {
		var ids []string
		for _, r := range s.ListByProducts([]string{"p1", "p2"}) {
			ids = append(ids, r.ID)
		}
		if !reflect.DeepEqual(ids, []string{b, a}) {
			t.Fatalf("urutan = %v", ids)
		}
	})
	t.Run("remove_requires_review_exists", func(t *testing.T) {
		want(t, s.Remove(a), "")
		want(t, s.Remove(a), errs.NotFound)
	})
	t.Run("removeByBuyer_only_that_buyer", func(t *testing.T) {
		s.RemoveByBuyer("b2")
		if len(s.List("p2")) != 0 || len(s.List("p3")) != 1 {
			t.Fatal("RemoveByBuyer salah sasaran")
		}
	})
}

func TestRatingSummary(t *testing.T) {
	s := New(nil)
	_, _ = s.Add("b1", "i1", "p1", 5, "")
	_, _ = s.Add("b2", "i2", "p1", 4, "")
	_, _ = s.Add("b3", "i3", "p2", 3, "")
	got := s.RatingSummary([]string{"p1", "p2", "p3"})
	want2 := map[string]Summary{"p1": {4.5, 2}, "p2": {3, 1}}
	if !reflect.DeepEqual(got, want2) {
		t.Fatalf("got %v", got)
	}
	if len(s.RatingSummary(nil)) != 0 {
		t.Fatal("ringkasan kosong seharusnya kosong")
	}
}

package notification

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

func ticking() func() time.Time {
	t := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return func() time.Time { t = t.Add(time.Second); return t }
}

func TestNotify(t *testing.T) {
	s := New(nil)
	t.Run("requires_user_not_blank", func(t *testing.T) {
		_, err := s.Notify(" ", OrderPlaced, "")
		want(t, err, errs.Invalid)
	})
	t.Run("effects_stores_kind_order_and_unread", func(t *testing.T) {
		_, err := s.Notify("u1", PaymentReported, "o1")
		want(t, err, "")
		n := s.List("u1", 0)[0]
		if n.Kind != PaymentReported || n.OrderID != "o1" || n.ReadAt != nil {
			t.Fatalf("n = %+v", n)
		}
	})
}

func TestList(t *testing.T) {
	s := New(ticking())
	a, _ := s.Notify("u1", OrderPlaced, "o1")
	b, _ := s.Notify("u1", PaymentConfirmed, "o1")
	_, _ = s.Notify("u2", OrderReady, "o2")
	t.Run("effects_newest_first", func(t *testing.T) {
		l := s.List("u1", 0)
		if len(l) != 2 || l[0].ID != b || l[1].ID != a {
			t.Fatalf("urutan = %+v", l)
		}
	})
	t.Run("effects_limit", func(t *testing.T) {
		if len(s.List("u1", 1)) != 1 {
			t.Fatal("limit tidak berlaku")
		}
	})
	t.Run("effects_default_limit_is_30", func(t *testing.T) {
		for i := 0; i < 35; i++ {
			_, _ = s.Notify("u3", OrderPlaced, "")
		}
		if len(s.List("u3", 0)) != 30 {
			t.Fatal("default limit bukan 30")
		}
	})
}

func TestMarkRead(t *testing.T) {
	s := New(nil)
	a, _ := s.Notify("u1", OrderPlaced, "")
	_, _ = s.Notify("u1", OrderReady, "")
	_, _ = s.Notify("u2", OrderReady, "")
	t.Run("requires_owner_and_existing", func(t *testing.T) {
		want(t, s.MarkRead(a, "u2"), errs.NotFound)
		want(t, s.MarkRead("zz", "u1"), errs.NotFound)
	})
	t.Run("effects_idempotent_and_updates_unread", func(t *testing.T) {
		want(t, s.MarkRead(a, "u1"), "")
		want(t, s.MarkRead(a, "u1"), "")
		if s.UnreadCount("u1") != 1 {
			t.Fatalf("unread = %d", s.UnreadCount("u1"))
		}
	})
	t.Run("markAllRead_only_for_that_user", func(t *testing.T) {
		s.MarkAllRead("u1")
		if s.UnreadCount("u1") != 0 || s.UnreadCount("u2") != 1 {
			t.Fatal("markAllRead salah sasaran")
		}
	})
	t.Run("removeByUser_only_that_user", func(t *testing.T) {
		s.RemoveByUser("u1")
		if len(s.List("u1", 0)) != 0 || len(s.List("u2", 0)) != 1 {
			t.Fatal("removeByUser salah sasaran")
		}
	})
}

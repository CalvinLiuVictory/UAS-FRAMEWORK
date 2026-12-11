package authentication

import (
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

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func verified(t *testing.T, s *Store, email string) (string, string) {
	t.Helper()
	r, err := s.Register("Ani", email, "rahasia123", Buyer)
	want(t, err, "")
	_, err = s.VerifyEmail(r.VerificationToken)
	want(t, err, "")
	tok, err := s.Login(email, "rahasia123")
	want(t, err, "")
	return r.User, tok
}

func TestRegister(t *testing.T) {
	s := New(Options{})
	t.Run("requires_role_buyer_or_seller", func(t *testing.T) {
		_, err := s.Register("A", "a@x.id", "rahasia123", Admin)
		want(t, err, errs.Invalid)
	})
	t.Run("requires_valid_name_password_email", func(t *testing.T) {
		for _, c := range [][3]string{{" ", "a@x.id", "rahasia123"}, {"A", "a@x.id", "1234567"}, {"A", "a@b", "rahasia123"}} {
			_, err := s.Register(c[0], c[1], c[2], Buyer)
			want(t, err, errs.Invalid)
		}
		_, err := s.Register("A", "a@x.id", "12345678", Buyer)
		want(t, err, "")
	})
	t.Run("requires_email_unique_case_insensitive", func(t *testing.T) {
		_, err := s.Register("B", "A@X.id", "rahasia123", Buyer)
		want(t, err, errs.Conflict)
	})
}

func TestVerifyAndLogin(t *testing.T) {
	c := &clock{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	s := New(Options{Now: c.now, TokenHours: 1})
	r, _ := s.Register("A", "a@x.id", "rahasia123", Seller)
	t.Run("login_requires_verified_email", func(t *testing.T) {
		_, err := s.Login("a@x.id", "rahasia123")
		want(t, err, errs.Forbidden)
	})
	t.Run("verify_requires_valid_token", func(t *testing.T) {
		_, err := s.VerifyEmail("salah")
		want(t, err, errs.Invalid)
	})
	t.Run("verify_effects_then_token_single_use", func(t *testing.T) {
		_, err := s.VerifyEmail(r.VerificationToken)
		want(t, err, "")
		_, err = s.VerifyEmail(r.VerificationToken)
		want(t, err, errs.Invalid)
	})
	t.Run("login_requires_correct_credentials_case_insensitive_email", func(t *testing.T) {
		_, err := s.Login("a@x.id", "salah-salah")
		want(t, err, errs.Unauthenticated)
		_, err = s.Login("tidak@ada.id", "rahasia123")
		want(t, err, errs.Unauthenticated)
		tok, err := s.Login("A@X.ID", "rahasia123")
		want(t, err, "")
		if tok == "" {
			t.Fatal("token kosong")
		}
	})
	t.Run("verify_requires_unexpired_token", func(t *testing.T) {
		r2, _ := s.Register("B", "b@x.id", "rahasia123", Buyer)
		c.t = c.t.Add(2 * time.Hour)
		_, err := s.VerifyEmail(r2.VerificationToken)
		want(t, err, errs.Invalid)
	})
}

func TestSessions(t *testing.T) {
	c := &clock{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	s := New(Options{Now: c.now, SessionHours: 1})
	uid, tok := verified(t, s, "a@x.id")
	t.Run("getUser_effects_returns_user", func(t *testing.T) {
		got, err := s.GetUser(tok)
		want(t, err, "")
		if got != uid {
			t.Fatal("user salah")
		}
	})
	t.Run("getUser_requires_unexpired_session_boundary", func(t *testing.T) {
		c.t = c.t.Add(time.Hour) // tepat di batas masih sah
		_, err := s.GetUser(tok)
		want(t, err, "")
		c.t = c.t.Add(time.Second)
		_, err = s.GetUser(tok)
		want(t, err, errs.Unauthenticated)
	})
	t.Run("getUser_requires_known_token", func(t *testing.T) {
		_, err := s.GetUser("bukan")
		want(t, err, errs.Unauthenticated)
	})
	t.Run("logout_requires_session_and_revokes_it", func(t *testing.T) {
		c.t = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		tok2, _ := s.Login("a@x.id", "rahasia123")
		want(t, s.Logout(tok2), "")
		want(t, s.Logout(tok2), errs.NotFound)
	})
}

func TestProfileAndPassword(t *testing.T) {
	s := New(Options{})
	uid, _ := verified(t, s, "ani@x.id")
	t.Run("profile_requires_user_exists", func(t *testing.T) {
		_, err := s.ProfileOf("zz")
		want(t, err, errs.NotFound)
		role, _ := s.GetRole(uid)
		if role != Buyer {
			t.Fatal("role salah")
		}
	})
	t.Run("updateProfile_requires_name_1_to_80", func(t *testing.T) {
		want(t, s.UpdateProfile(uid, " "), errs.Invalid)
		want(t, s.UpdateProfile(uid, strings.Repeat("x", 81)), errs.Invalid)
		want(t, s.UpdateProfile(uid, "  Ani Baru "), "")
		if p, _ := s.ProfileOf(uid); p.Name != "Ani Baru" {
			t.Fatalf("nama = %q", p.Name)
		}
	})
	t.Run("changePassword_requires_current_new_length_and_different", func(t *testing.T) {
		want(t, s.ChangePassword(uid, "salah-salah", "passwordbaru1"), errs.Unauthenticated)
		want(t, s.ChangePassword(uid, "rahasia123", "pendek"), errs.Invalid)
		want(t, s.ChangePassword(uid, "rahasia123", "rahasia123"), errs.Invalid)
	})
	t.Run("changePassword_effects_new_password_works", func(t *testing.T) {
		want(t, s.ChangePassword(uid, "rahasia123", "passwordbaru1"), "")
		_, err := s.Login("ani@x.id", "rahasia123")
		want(t, err, errs.Unauthenticated)
		_, err = s.Login("ani@x.id", "passwordbaru1")
		want(t, err, "")
	})
}

func TestDeleteAccountAndAdmin(t *testing.T) {
	s := New(Options{})
	uid, tok := verified(t, s, "a@x.id")
	t.Run("requires_correct_password", func(t *testing.T) { want(t, s.DeleteAccount(uid, "salah-salah"), errs.Unauthenticated) })
	t.Run("effects_revokes_sessions_and_anonymizes", func(t *testing.T) {
		want(t, s.DeleteAccount(uid, "rahasia123"), "")
		_, err := s.GetUser(tok)
		want(t, err, errs.Unauthenticated)
		if p, _ := s.ProfileOf(uid); p.Name != "" {
			t.Fatal("nama belum dianonimkan")
		}
		_, err = s.Login("a@x.id", "rahasia123")
		want(t, err, errs.Unauthenticated)
	})
	t.Run("createAdmin_effects_admin_can_login", func(t *testing.T) {
		id := s.CreateAdmin("Admin", "Admin@X.id", "rahasia123")
		if r, _ := s.GetRole(id); r != Admin {
			t.Fatal("bukan admin")
		}
		_, err := s.Login("admin@x.id", "rahasia123")
		want(t, err, "")
	})
}

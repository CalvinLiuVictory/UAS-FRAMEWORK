package authentication

import (
	"strings"
	"testing"
)

func TestPasswordHash(t *testing.T) {
	t.Run("hash_uses_argon2id_format", func(t *testing.T) {
		h := hashPassword("rahasia123")
		if !strings.HasPrefix(h, "$argon2id$v=19$m=19456,t=2,p=1$") || strings.Contains(h, "rahasia123") {
			t.Fatalf("format hash = %q", h)
		}
	})
	t.Run("hash_is_salted", func(t *testing.T) {
		hash1 := hashPassword("sama")
		hash2 := hashPassword("sama")

		if hash1 == hash2 {
			t.Fatal("dua hash kata sandi yang sama tidak boleh identik")
		}
	})
	t.Run("check_accepts_correct_and_rejects_wrong", func(t *testing.T) {
		h := hashPassword("rahasia123")
		if !checkPassword("rahasia123", h) || checkPassword("salah", h) {
			t.Fatal("checkPassword salah")
		}
	})
	t.Run("check_rejects_malformed_hashes", func(t *testing.T) {
		for _, bad := range []string{"", "plain", "$argon2id$v=19$m=1,t=1,p=1$x$y", "$bcrypt$v=19$m=1,t=1,p=1$a$b",
			"$argon2id$v=18$m=19456,t=2,p=1$AAAA$AAAA", "$argon2id$v=19$m=0,t=0,p=0$AAAA$AAAA", "$argon2id$v=19$m=19456,t=2,p=1$!!$AAAA"} {
			if checkPassword("x", bad) {
				t.Fatalf("hash rusak diterima: %q", bad)
			}
		}
	})
}

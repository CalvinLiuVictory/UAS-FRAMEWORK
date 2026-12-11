package errs

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestCodeOfAndStatus(t *testing.T) {
	cases := map[Code]int{Invalid: 400, Unauthenticated: 401, Forbidden: 403, NotFound: 404, Conflict: 409, "": http.StatusInternalServerError}
	for c, want := range cases {
		if got := HTTPStatus(c); got != want {
			t.Errorf("HTTPStatus(%q)=%d, want %d", c, got, want)
		}
	}
	wrapped := fmt.Errorf("bungkus: %w", New(NotFound, "x"))
	if CodeOf(wrapped) != NotFound {
		t.Error("CodeOf harus menembus galat terbungkus")
	}
	if CodeOf(errors.New("lain")) != "" {
		t.Error("galat biasa tidak punya kode")
	}
	if New(Conflict, "pesan").Error() != "CONFLICT: pesan" {
		t.Error("format pesan salah")
	}
}

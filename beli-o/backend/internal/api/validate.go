package api

import (
	"net/http"
	"net/mail"
	"regexp"
	"strconv"
	"unicode/utf8"
)

var idRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// validator mengumpulkan galat per field (validasi sisi server, yang dinilai).
type validator struct{ fields []fieldErr }

func (v *validator) add(field, msg string) { v.fields = append(v.fields, fieldErr{field, msg}) }

func (v *validator) done() error {
	if len(v.fields) == 0 {
		return nil
	}
	return &apiError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "Input tidak valid", Details: v.fields}
}

func (v *validator) str(field, val string, min, max int) {
	if n := utf8.RuneCountInString(val); n < min || n > max {
		v.add(field, "panjang harus "+strconv.Itoa(min)+" sampai "+strconv.Itoa(max)+" karakter")
	}
}

func (v *validator) intIn(field string, val, lo, hi int) {
	if val < lo || val > hi {
		v.add(field, "harus "+strconv.Itoa(lo)+" sampai "+strconv.Itoa(hi))
	}
}

func (v *validator) oneOf(field, val string, allowed ...string) {
	for _, a := range allowed {
		if val == a {
			return
		}
	}
	v.add(field, "nilai tidak dikenal")
}

func (v *validator) email(field, val string) {
	a, err := mail.ParseAddress(val)
	if err != nil || a.Address != val || len(val) > 254 {
		v.add(field, "email tidak valid")
	}
}

func (v *validator) id(field, val string) {
	if !idRe.MatchString(val) {
		v.add(field, "pengenal tidak valid")
	}
}

func (v *validator) url(field, val string, max int) {
	if val == "" {
		return
	}
	v.str(field, val, 1, max)
	u, err := parseHTTPURL(val)
	if err != nil || u == "" {
		v.add(field, "harus URL http atau https")
	}
}

// query: pembaca parameter query bertipe dengan batas.
func (v *validator) qInt(r *http.Request, name string, def, lo, hi int) int {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < lo || n > hi {
		v.add(name, "harus bilangan "+strconv.Itoa(lo)+" sampai "+strconv.Itoa(hi))
		return def
	}
	return n
}

func (v *validator) qOptInt(r *http.Request, name string, lo, hi int) *int {
	if r.URL.Query().Get(name) == "" {
		return nil
	}
	n := v.qInt(r, name, 0, lo, hi)
	return &n
}

func (v *validator) qBool(r *http.Request, name string) bool {
	switch r.URL.Query().Get(name) {
	case "", "false":
		return false
	case "true":
		return true
	}
	v.add(name, "harus true atau false")
	return false
}

func (v *validator) qStr(r *http.Request, name string, max int) string {
	s := r.URL.Query().Get(name)
	v.str(name, s, 0, max)
	return s
}

func pathID(r *http.Request, name string) (string, error) {
	id := chiParam(r, name)
	if !idRe.MatchString(id) {
		return "", &apiError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "Pengenal tidak valid", Details: []fieldErr{{name, "pengenal tidak valid"}}}
	}
	return id, nil
}

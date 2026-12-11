// Package errs berisi galat concept: kode yang dipetakan lapisan API ke status HTTP.
package errs

import (
	"errors"
	"net/http"
)

type Code string

const (
	Invalid         Code = "INVALID"
	NotFound        Code = "NOT_FOUND"
	Conflict        Code = "CONFLICT"
	Forbidden       Code = "FORBIDDEN"
	Unauthenticated Code = "UNAUTHENTICATED"
)

// Error dilempar saat klausa requires sebuah aksi tidak terpenuhi.
type Error struct {
	Code Code
	Msg  string
}

func (e *Error) Error() string { return string(e.Code) + ": " + e.Msg }

func New(c Code, msg string) error { return &Error{Code: c, Msg: msg} }

// CodeOf mengembalikan kode galat concept, atau "" bila err bukan galat concept.
func CodeOf(err error) Code {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func HTTPStatus(c Code) int {
	switch c {
	case Invalid:
		return http.StatusBadRequest
	case Unauthenticated:
		return http.StatusUnauthorized
	case Forbidden:
		return http.StatusForbidden
	case NotFound:
		return http.StatusNotFound
	case Conflict:
		return http.StatusConflict
	}
	return http.StatusInternalServerError
}

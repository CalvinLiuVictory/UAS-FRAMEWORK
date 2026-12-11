package api

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"belio/internal/errs"
)

type fieldErr struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// apiError adalah galat yang sudah berbentuk respons HTTP.
type apiError struct {
	Status  int
	Code    string
	Message string
	Details []fieldErr
}

func (e *apiError) Error() string { return e.Code + ": " + e.Message }

type errorBody struct {
	Error struct {
		Code    string     `json:"code"`
		Message string     `json:"message"`
		Details []fieldErr `json:"details,omitempty"`
	} `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func ok(w http.ResponseWriter, data any) { writeJSON(w, http.StatusOK, map[string]any{"data": data}) }
func created(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusCreated, map[string]any{"data": data})
}
func noContent(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }

// list menulis daftar berhalaman; total < 0 berarti jumlah keseluruhan tidak diketahui.
func list(w http.ResponseWriter, data any, page, size, total int) {
	body := map[string]any{"data": data, "page": page, "pageSize": size}
	if total >= 0 {
		body["total"] = total
	}
	writeJSON(w, http.StatusOK, body)
}

func paginate[T any](items []T, page, size int) []T {
	start := (page - 1) * size
	if start >= len(items) {
		return []T{}
	}
	return items[start:min(start+size, len(items))]
}

func conceptCode(c errs.Code) string {
	switch c {
	case errs.Invalid:
		return "VALIDATION_FAILED"
	default:
		return string(c)
	}
}

// writeError memetakan galat concept atau galat API ke format error yang konsisten.
func writeError(w http.ResponseWriter, err error) {
	var body errorBody
	status := http.StatusInternalServerError
	var ae *apiError
	var ce *errs.Error
	switch {
	case errors.As(err, &ae):
		status, body.Error.Code, body.Error.Message, body.Error.Details = ae.Status, ae.Code, ae.Message, ae.Details
	case errors.As(err, &ce):
		status, body.Error.Code, body.Error.Message = errs.HTTPStatus(ce.Code), conceptCode(ce.Code), ce.Msg
	default:
		slog.Error("galat internal", "err", err) // detail hanya di log, tidak ke klien
		body.Error.Code, body.Error.Message = "INTERNAL", "Terjadi kesalahan pada server"
	}
	writeJSON(w, status, body)
}

type handlerFunc func(http.ResponseWriter, *http.Request) error

func h(f handlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := f(w, r); err != nil {
			writeError(w, err)
		}
	}
}

// decode membaca satu objek JSON: Content-Type harus JSON, field tak dikenal ditolak,
// ukuran dibatasi (MaxBytesReader).
func (s *Server) decode(w http.ResponseWriter, r *http.Request, dst any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return &apiError{Status: http.StatusUnsupportedMediaType, Code: "UNSUPPORTED_MEDIA_TYPE", Message: "Content-Type harus application/json"}
	}
	r.Body = http.MaxBytesReader(w, r.Body, s.cfg.MaxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return &apiError{Status: http.StatusRequestEntityTooLarge, Code: "PAYLOAD_TOO_LARGE", Message: "Isi permintaan terlalu besar"}
		}
		return &apiError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "JSON tidak valid"}
	}
	if _, err := dec.Token(); err != io.EOF {
		return &apiError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "Isi permintaan harus satu objek JSON"}
	}
	return nil
}

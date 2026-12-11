package api

import (
	"errors"
	"io"
	"net/http"
	"slices"
	"time"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/sellerverification"
	"belio/internal/errs"
)

func (s *Server) applyPromotion(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		ListingID    string `json:"listingId"`
		DurationDays int    `json:"durationDays"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.id("listingId", in.ListingID)
	v.intIn("durationDays", in.DurationDays, 1, 90)
	if err := v.done(); err != nil {
		return err
	}
	id, err := s.app.ApplyPromotion(sessionOf(r), in.ListingID, in.DurationDays)
	if err != nil {
		return err
	}
	created(w, map[string]string{"id": id})
	return nil
}

func (s *Server) cancelPromotion(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.app.C.Promotion.Cancel(id, userOf(r)); err != nil {
		return err
	}
	noContent(w)
	return nil
}

func (s *Server) sellerPromotions(w http.ResponseWriter, r *http.Request) error {
	out := []promotionDTO{}
	for _, p := range s.app.C.Promotion.ListBySeller(userOf(r)) {
		out = append(out, toPromotion(p))
	}
	ok(w, out)
	return nil
}

func (s *Server) getPromotionSettings(w http.ResponseWriter, _ *http.Request) error {
	st := s.app.C.Promotion.GetSetting()
	ok(w, map[string]any{"totalSlots": st.TotalSlots, "smallSellerSharePercent": st.SmallSellerSharePercent})
	return nil
}

func (s *Server) setPromotionSettings(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		SmallSellerSharePercent *int `json:"smallSellerSharePercent"`
		TotalSlots              *int `json:"totalSlots"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	if in.SmallSellerSharePercent == nil && in.TotalSlots == nil {
		v.add("body", "minimal satu field harus diisi")
	}
	if in.SmallSellerSharePercent != nil {
		v.intIn("smallSellerSharePercent", *in.SmallSellerSharePercent, 0, 100)
	}
	if in.TotalSlots != nil {
		v.intIn("totalSlots", *in.TotalSlots, 1, 1000)
	}
	if err := v.done(); err != nil {
		return err
	}
	if in.SmallSellerSharePercent != nil {
		if err := s.app.SetSmallSellerShare(sessionOf(r), *in.SmallSellerSharePercent); err != nil {
			return err
		}
	}
	if in.TotalSlots != nil {
		if err := s.app.SetTotalSlots(sessionOf(r), *in.TotalSlots); err != nil {
			return err
		}
	}
	return s.getPromotionSettings(w, r)
}

func (s *Server) recommendations(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.app.GetRecommendations(sessionOf(r))
	if err != nil {
		return err
	}
	out := make([]productDTO, len(rows))
	for i, p := range rows {
		out[i] = toProduct(p, s.app.C.Promotion.IsPromoted(p.ID))
	}
	ok(w, out)
	return nil
}

func (s *Server) notifications(w http.ResponseWriter, r *http.Request) error {
	user := userOf(r)
	items := []notificationDTO{}
	for _, n := range s.app.C.Notification.List(user, 50) {
		items = append(items, toNotification(n))
	}
	ok(w, map[string]any{"items": items, "unread": s.app.C.Notification.UnreadCount(user)})
	return nil
}

func (s *Server) readNotification(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.app.C.Notification.MarkRead(id, userOf(r)); err != nil {
		return err
	}
	noContent(w)
	return nil
}

func (s *Server) readAllNotifications(w http.ResponseWriter, r *http.Request) error {
	s.app.C.Notification.MarkAllRead(userOf(r))
	noContent(w)
	return nil
}

func (s *Server) sellerStats(w http.ResponseWriter, r *http.Request) error {
	st, err := s.app.SellerStats(sessionOf(r))
	if err != nil {
		return err
	}
	ok(w, toStats(st))
	return nil
}

func (s *Server) verificationStatus(w http.ResponseWriter, r *http.Request) error {
	ok(w, map[string]string{"status": string(s.app.C.Verification.StatusOf(userOf(r)))})
	return nil
}

const (
	maxImageBytes = 4 << 20
	documentPath  = "/api/v1/verifications/documents/"
)

// submitVerification menerima multipart/form-data dengan field `file` (foto KTP).
// Jenis berkas ditentukan dari isinya, bukan dari header yang dikirim klien.
func (s *Server) submitVerification(w http.ResponseWriter, r *http.Request) error {
	tooBig := &apiError{Status: http.StatusRequestEntityTooLarge, Code: "PAYLOAD_TOO_LARGE", Message: "Ukuran maksimal 4 MB"}
	invalid := &apiError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "Kirim satu foto JPG, PNG, atau WebP pada field file"}
	const limit = maxImageBytes + 64<<10 // sisa untuk pembungkus multipart
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	if err := r.ParseMultipartForm(limit); err != nil { // #nosec G120 -- body dibatasi MaxBytesReader
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return tooBig
		}
		return invalid
	}
	f, head, err := r.FormFile("file")
	if err != nil {
		return invalid
	}
	defer func() { _ = f.Close() }()
	if head.Size > maxImageBytes {
		return tooBig
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	contentType := http.DetectContentType(data)
	if !slices.Contains([]string{"image/jpeg", "image/png", "image/webp"}, contentType) {
		return invalid
	}
	id, err := s.app.SubmitVerification(userOf(r), documentPath, contentType, data)
	if err != nil {
		return err
	}
	created(w, map[string]string{"id": id})
	return nil
}

// verificationDocument: foto KTP, hanya untuk admin dan penjual pemiliknya.
func (s *Server) verificationDocument(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	d, err := s.app.C.Verification.Document(id)
	if err != nil {
		return err
	}
	if roleOf(r) != authentication.Admin && d.Seller != userOf(r) {
		return errs.New(errs.NotFound, "Dokumen tidak ada")
	}
	w.Header().Set("Content-Type", d.ContentType)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Disposition", "inline")
	_, _ = w.Write(d.Data)
	return nil
}

func (s *Server) listVerifications(w http.ResponseWriter, r *http.Request) error {
	v := &validator{}
	status := v.qStr(r, "status", 20)
	if status != "" {
		v.oneOf("status", status, "PENDING", "APPROVED", "REJECTED")
	}
	email := v.qStr(r, "email", 254)
	if err := v.done(); err != nil {
		return err
	}
	rows, err := s.app.ListVerifications(sellerverification.Status(status), email)
	if err != nil {
		return err
	}
	out := []verificationDTO{}
	for _, x := range rows {
		dto := toVerification(x.Request)
		dto.SellerName, dto.SellerEmail = x.SellerName, x.SellerEmail
		out = append(out, dto)
	}
	ok(w, out)
	return nil
}

func (s *Server) approveVerification(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.app.ApproveVerification(sessionOf(r), id); err != nil {
		return err
	}
	noContent(w)
	return nil
}

func (s *Server) rejectVerification(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.str("reason", in.Reason, 1, 300)
	if err := v.done(); err != nil {
		return err
	}
	if err := s.app.RejectVerification(sessionOf(r), id, in.Reason); err != nil {
		return err
	}
	noContent(w)
	return nil
}

func (s *Server) adminSummary(w http.ResponseWriter, r *http.Request) error {
	v := &validator{}
	now := time.Now()
	parse := func(name string, def time.Time) time.Time {
		raw := r.URL.Query().Get(name)
		if raw == "" {
			return def
		}
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			v.add(name, "format harus RFC 3339, misalnya 2026-12-01T00:00:00Z")
			return def
		}
		return t
	}
	from := parse("from", now.AddDate(0, 0, -30))
	to := parse("to", now)
	if err := v.done(); err != nil {
		return err
	}
	rep, err := s.app.OrderSummary(sessionOf(r), from, to)
	if err != nil {
		return err
	}
	ok(w, map[string]int{"orderCount": rep.OrderCount, "totalIdr": rep.TotalIDR, "activeSellers": rep.ActiveSellers})
	return nil
}

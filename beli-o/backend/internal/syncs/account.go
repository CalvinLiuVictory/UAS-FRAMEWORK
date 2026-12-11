package syncs

import (
	"errors"
	"strings"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/sellerverification"
	"belio/internal/errs"
)

// Register (S01): setelah akun dibuat, preferensi awal dibuat (personalisasi mati).
func (a *App) Register(name, email, password string, role authentication.Role) (authentication.Registration, error) {
	reg, err := a.C.Auth.Register(name, email, password, role)
	if err != nil {
		return reg, err
	}
	return reg, a.C.Promotion.InitializePreferences(reg.User)
}

// VerifyEmail (S02): setelah email terverifikasi, pengguna masuk komunitas bila domain cocok.
func (a *App) VerifyEmail(token string) error {
	userID, err := a.C.Auth.VerifyEmail(token)
	if err != nil {
		return err
	}
	p, err := a.C.Auth.ProfileOf(userID)
	if err != nil {
		return err
	}
	d := DomainOf(p.Email)
	if a.C.Community.MatchesDomain(d) {
		return a.C.Community.JoinByDomain(userID, d)
	}
	return nil
}

// DeleteAccount (S23, dengan cascade S24 sampai S28 dan S37): requires tidak ada pesanan terbuka.
func (a *App) DeleteAccount(session, password string) error {
	user, err := a.UserOf(session)
	if err != nil {
		return err
	}
	for _, o := range a.C.Order.List(user) {
		if isOpen(o.Status) {
			return errs.New(errs.Conflict, "Masih ada pesanan terbuka")
		}
	}
	if err := a.C.Auth.DeleteAccount(user, password); err != nil {
		return err
	}
	a.C.Promotion.RemovePreferences(user)
	a.C.Cart.DeleteCart(user)
	a.C.Community.RemoveUser(user)
	a.C.Review.RemoveByBuyer(user)
	if err := a.C.Order.Anonymize(user); err != nil {
		return err
	}
	a.C.Notification.RemoveByUser(user)
	return a.C.Verification.RemoveDocuments(user) // S38: foto KTP ikut terhapus
}

// SubmitVerification menyimpan foto KTP lalu mengajukan verifikasi dengan bukti documentPath+ID.
// Foto dibuang bila pengajuan ditolak concept.
// shortcut: unggah dan ajukan bukan satu transaksi (crash di antaranya meninggalkan foto yatim sampai
// akun dihapus); satukan bila itu jadi masalah.
func (a *App) SubmitVerification(user, documentPath, contentType string, data []byte) (string, error) {
	doc, err := a.C.Verification.UploadDocument(user, contentType, data)
	if err != nil {
		return "", err
	}
	id, err := a.C.Verification.Submit(user, documentPath+doc)
	if err != nil {
		return "", errors.Join(err, a.C.Verification.RemoveDocument(doc))
	}
	return id, nil
}

// VerificationRow adalah pengajuan beserta nama dan email penjualnya (untuk admin).
type VerificationRow struct {
	sellerverification.Request
	SellerName, SellerEmail string
}

// ListVerifications: filter status dan potongan email (keduanya opsional). Akun terhapus dilewati.
func (a *App) ListVerifications(status sellerverification.Status, email string) ([]VerificationRow, error) {
	needle := strings.ToLower(email)
	out := []VerificationRow{}
	for _, v := range a.C.Verification.List(status) {
		p, err := a.C.Auth.ProfileOf(v.Seller)
		if errs.CodeOf(err) == errs.NotFound {
			continue
		}
		if err != nil {
			return nil, err
		}
		if p.Name != "" && strings.Contains(strings.ToLower(p.Email), needle) {
			out = append(out, VerificationRow{v, p.Name, p.Email})
		}
	}
	return out, nil
}

// ApproveVerification (S17): hanya ADMIN.
func (a *App) ApproveVerification(session, requestID string) error {
	admin, err := a.AsRole(session, authentication.Admin)
	if err != nil {
		return err
	}
	return a.C.Verification.Approve(requestID, admin)
}

// RejectVerification (S18): hanya ADMIN.
func (a *App) RejectVerification(session, requestID, reason string) error {
	admin, err := a.AsRole(session, authentication.Admin)
	if err != nil {
		return err
	}
	return a.C.Verification.Reject(requestID, admin, reason)
}

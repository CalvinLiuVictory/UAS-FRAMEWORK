package sellerverification

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

// NewWithDB membuat Store yang menyimpan data di PostgreSQL
// (tabel SellerVerification dan VerificationDocument).
func NewWithDB(db *sql.DB, now func() time.Time) (*Store, error) {
	if db == nil {
		return nil, errors.New("koneksi PostgreSQL tidak boleh nil")
	}
	s := New(now)
	s.db = db
	return s, nil
}

func (s *Store) submitDB(seller, evidenceURL string) (string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return "", fmt.Errorf("mulai transaksi pengajuan verifikasi: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Kunci per penjual agar dua pengajuan serentak tidak sama-sama lolos.
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtext($1))`, "seller-verification:"+seller); err != nil {
		return "", fmt.Errorf("kunci pengajuan verifikasi: %w", err)
	}
	var active bool
	err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM "SellerVerification"
		WHERE "sellerId" = $1 AND "status" IN ('PENDING', 'APPROVED'))`, seller).Scan(&active)
	if err != nil {
		return "", fmt.Errorf("cek pengajuan verifikasi: %w", err)
	}
	if active {
		return "", errs.New(errs.Conflict, "Sudah ada pengajuan PENDING atau APPROVED")
	}
	rid := id.New()
	if _, err := tx.Exec(`INSERT INTO "SellerVerification" ("id", "sellerId", "evidenceUrl", "submittedAt")
		VALUES ($1, $2, $3, $4)`, rid, seller, evidenceURL, s.now().UTC()); err != nil {
		return "", fmt.Errorf("simpan pengajuan verifikasi: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit pengajuan verifikasi: %w", err)
	}
	return rid, nil
}

// reviewDB mengubah satu pengajuan PENDING menjadi APPROVED atau REJECTED.
func (s *Store) reviewDB(requestID string, status Status, reviewer, reason string) error {
	var current string
	err := s.db.QueryRow(`SELECT "status"::text FROM "SellerVerification" WHERE "id" = $1`, requestID).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		return errs.New(errs.NotFound, "Pengajuan tidak ada")
	}
	if err != nil {
		return fmt.Errorf("baca pengajuan verifikasi: %w", err)
	}
	if status == Rejected && strings.TrimSpace(reason) == "" && Status(current) == Pending {
		return errs.New(errs.Invalid, "Alasan tidak boleh kosong")
	}
	res, err := s.db.Exec(`UPDATE "SellerVerification"
		SET "status" = $2::"VerificationStatus", "reviewedBy" = $3, "rejectionReason" = NULLIF($4, ''), "reviewedAt" = $5
		WHERE "id" = $1 AND "status" = 'PENDING'`, requestID, string(status), reviewer, reason, s.now().UTC())
	if err != nil {
		return fmt.Errorf("tinjau pengajuan verifikasi: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errs.New(errs.Conflict, "Pengajuan bukan PENDING")
	}
	return nil
}

func (s *Store) listDB(filter Status) []Request {
	out := []Request{}
	rs, err := s.db.Query(`SELECT "id", "sellerId", "evidenceUrl", "status"::text,
		COALESCE("reviewedBy", ''), COALESCE("rejectionReason", ''), "submittedAt", "reviewedAt"
		FROM "SellerVerification" WHERE $1 = '' OR "status"::text = $1
		ORDER BY "submittedAt", "id"`, string(filter))
	if err != nil {
		slog.Error("sellerverification: List gagal", "err", err)
		return out
	}
	defer func() { _ = rs.Close() }()
	for rs.Next() {
		var r Request
		if err := rs.Scan(&r.ID, &r.Seller, &r.EvidenceURL, &r.Status, &r.ReviewedBy, &r.RejectionReason, &r.SubmittedAt, &r.ReviewedAt); err != nil {
			slog.Error("sellerverification: List gagal", "err", err)
			return []Request{}
		}
		out = append(out, r)
	}
	if err := rs.Err(); err != nil {
		slog.Error("sellerverification: List gagal", "err", err)
		return []Request{}
	}
	return out
}

func (s *Store) statusOfDB(seller string) Status {
	var status Status
	err := s.db.QueryRow(`SELECT "status"::text FROM "SellerVerification" WHERE "sellerId" = $1
		ORDER BY "submittedAt" DESC, "id" DESC LIMIT 1`, seller).Scan(&status)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			slog.Error("sellerverification: StatusOf gagal", "err", err)
		}
		return Unverified
	}
	return status
}

func (s *Store) approvedSellersDB(sellers []string) []string {
	out := []string{}
	if len(sellers) == 0 {
		return out
	}
	rs, err := s.db.Query(`SELECT "sellerId" FROM (
			SELECT DISTINCT ON ("sellerId") "sellerId", "status" FROM "SellerVerification"
			WHERE "sellerId" = ANY($1) ORDER BY "sellerId", "submittedAt" DESC, "id" DESC
		) latest WHERE "status" = 'APPROVED'`, sellers)
	if err != nil {
		slog.Error("sellerverification: ApprovedSellers gagal", "err", err)
		return out
	}
	defer func() { _ = rs.Close() }()
	var approved []string
	for rs.Next() {
		var seller string
		if err := rs.Scan(&seller); err != nil {
			slog.Error("sellerverification: ApprovedSellers gagal", "err", err)
			return out
		}
		approved = append(approved, seller)
	}
	if err := rs.Err(); err != nil {
		slog.Error("sellerverification: ApprovedSellers gagal", "err", err)
		return out
	}
	for _, x := range sellers { // urutan mengikuti input, sama seperti penyimpanan memori
		if slices.Contains(approved, x) {
			out = append(out, x)
		}
	}
	return out
}

func (s *Store) uploadDocumentDB(seller, contentType string, data []byte) (string, error) {
	did := id.New()
	if _, err := s.db.Exec(`INSERT INTO "VerificationDocument" ("id", "sellerId", "contentType", "data", "createdAt")
		VALUES ($1, $2, $3, $4, $5)`, did, seller, contentType, data, s.now().UTC()); err != nil {
		return "", fmt.Errorf("simpan dokumen verifikasi: %w", err)
	}
	return did, nil
}

func (s *Store) documentDB(documentID string) (Document, error) {
	d := Document{ID: documentID}
	err := s.db.QueryRow(`SELECT "sellerId", "contentType", "data", "createdAt"
		FROM "VerificationDocument" WHERE "id" = $1`, documentID).Scan(&d.Seller, &d.ContentType, &d.Data, &d.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Document{}, errs.New(errs.NotFound, "Dokumen tidak ada")
	}
	if err != nil {
		return Document{}, fmt.Errorf("baca dokumen verifikasi: %w", err)
	}
	return d, nil
}

func (s *Store) removeDocumentsDB(column, value string) error {
	query := `DELETE FROM "VerificationDocument" WHERE "id" = $1`
	if column == "sellerId" {
		query = `DELETE FROM "VerificationDocument" WHERE "sellerId" = $1`
	}
	if _, err := s.db.Exec(query, value); err != nil {
		return fmt.Errorf("hapus dokumen verifikasi: %w", err)
	}
	return nil
}

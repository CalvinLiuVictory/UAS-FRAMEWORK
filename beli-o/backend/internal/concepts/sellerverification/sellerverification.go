// Package sellerverification: concept SellerVerification. Tidak boleh mengimpor concept lain.
package sellerverification

import (
	"database/sql"
	"slices"
	"strings"
	"sync"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

type Status string

const (
	Unverified Status = "UNVERIFIED"
	Pending    Status = "PENDING"
	Approved   Status = "APPROVED"
	Rejected   Status = "REJECTED"
)

type Request struct {
	ID, Seller, EvidenceURL string
	Status                  Status
	ReviewedBy              string
	RejectionReason         string
	SubmittedAt             time.Time
	ReviewedAt              *time.Time
}

// Document adalah foto KTP yang diunggah penjual. Disimpan terpisah dari pengajuan.
type Document struct {
	ID, Seller, ContentType string
	Data                    []byte
	CreatedAt               time.Time
}

type Store struct {
	db   *sql.DB // nil = penyimpanan memori (lihat postgres.go)
	mu   sync.Mutex
	now  func() time.Time
	rows []*Request
	docs map[string]Document
}

func New(now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{now: now, docs: map[string]Document{}}
}

func (s *Store) pending(requestID string) (*Request, error) {
	for _, r := range s.rows {
		if r.ID == requestID {
			if r.Status != Pending {
				return nil, errs.New(errs.Conflict, "Pengajuan bukan PENDING")
			}
			return r, nil
		}
	}
	return nil, errs.New(errs.NotFound, "Pengajuan tidak ada")
}

func (s *Store) latest(seller string) *Request {
	var last *Request
	for _, r := range s.rows {
		if r.Seller == seller && (last == nil || !r.SubmittedAt.Before(last.SubmittedAt)) {
			last = r
		}
	}
	return last
}

// Submit: requires bukti tidak kosong dan tidak ada pengajuan PENDING atau APPROVED.
func (s *Store) Submit(seller, evidenceURL string) (string, error) {
	if strings.TrimSpace(evidenceURL) == "" {
		return "", errs.New(errs.Invalid, "Bukti tidak boleh kosong")
	}
	if s.db != nil {
		return s.submitDB(seller, evidenceURL)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.rows {
		if r.Seller == seller && (r.Status == Pending || r.Status == Approved) {
			return "", errs.New(errs.Conflict, "Sudah ada pengajuan PENDING atau APPROVED")
		}
	}
	r := &Request{ID: id.New(), Seller: seller, EvidenceURL: evidenceURL, Status: Pending, SubmittedAt: s.now()}
	s.rows = append(s.rows, r)
	return r.ID, nil
}

// UploadDocument: requires isi tidak kosong. Mengembalikan ID dokumen.
func (s *Store) UploadDocument(seller, contentType string, data []byte) (string, error) {
	if len(data) == 0 {
		return "", errs.New(errs.Invalid, "Berkas tidak boleh kosong")
	}
	if s.db != nil {
		return s.uploadDocumentDB(seller, contentType, data)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d := Document{ID: id.New(), Seller: seller, ContentType: contentType, Data: slices.Clone(data), CreatedAt: s.now()}
	s.docs[d.ID] = d
	return d.ID, nil
}

// Document: requires dokumen ada.
func (s *Store) Document(documentID string) (Document, error) {
	if s.db != nil {
		return s.documentDB(documentID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.docs[documentID]
	if !ok {
		return Document{}, errs.New(errs.NotFound, "Dokumen tidak ada")
	}
	return d, nil
}

// RemoveDocument: effects: menghapus satu dokumen bila ada.
func (s *Store) RemoveDocument(documentID string) error {
	if s.db != nil {
		return s.removeDocumentsDB("id", documentID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.docs, documentID)
	return nil
}

// RemoveDocuments: effects: menghapus semua dokumen milik penjual.
func (s *Store) RemoveDocuments(seller string) error {
	if s.db != nil {
		return s.removeDocumentsDB("sellerId", seller)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, d := range s.docs {
		if d.Seller == seller {
			delete(s.docs, key)
		}
	}
	return nil
}

// Approve: requires pengajuan ada dan PENDING.
func (s *Store) Approve(requestID, reviewer string) error {
	if s.db != nil {
		return s.reviewDB(requestID, Approved, reviewer, "")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.pending(requestID)
	if err != nil {
		return err
	}
	t := s.now()
	r.Status, r.ReviewedBy, r.ReviewedAt = Approved, reviewer, &t
	return nil
}

// Reject: requires pengajuan ada dan PENDING, alasan tidak kosong.
func (s *Store) Reject(requestID, reviewer, reason string) error {
	if s.db != nil {
		return s.reviewDB(requestID, Rejected, reviewer, reason)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.pending(requestID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(reason) == "" {
		return errs.New(errs.Invalid, "Alasan tidak boleh kosong")
	}
	t := s.now()
	r.Status, r.RejectionReason, r.ReviewedBy, r.ReviewedAt = Rejected, reason, reviewer, &t
	return nil
}

// StatusOf: status pengajuan terakhir, atau UNVERIFIED.
func (s *Store) StatusOf(seller string) Status {
	if s.db != nil {
		return s.statusOfDB(seller)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if r := s.latest(seller); r != nil {
		return r.Status
	}
	return Unverified
}

// List: semua pengajuan, atau yang berstatus tertentu bila filter tidak kosong.
func (s *Store) List(filter Status) []Request {
	if s.db != nil {
		return s.listDB(filter)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Request{}
	for _, r := range s.rows {
		if filter == "" || r.Status == filter {
			out = append(out, *r)
		}
	}
	return out
}

func (s *Store) ApprovedSellers(sellers []string) []string {
	if s.db != nil {
		return s.approvedSellersDB(sellers)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []string{}
	for _, x := range sellers {
		if r := s.latest(x); r != nil && r.Status == Approved {
			out = append(out, x)
		}
	}
	return out
}

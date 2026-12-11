package sellerverification

import (
	"context"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"belio/internal/database"
	"belio/internal/errs"
	"belio/internal/id"
)

// Hanya jalan bila TEST_DATABASE_URL menunjuk database uji yang sudah dimigrasi (jangan produksi).
func TestPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL kosong")
	}
	db, err := database.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	open := func() *Store { // instance baru = simulasi restart
		s, err := NewWithDB(db, nil)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := open()
	seller, other := id.New(), id.New()

	doc, err := s.UploadDocument(seller, "image/png", []byte{0, 1, 2})
	want(t, err, "")

	// Pengajuan serentak: tepat satu yang berhasil.
	var wg sync.WaitGroup
	results := make(chan string, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if rid, err := s.Submit(seller, "/doc/"+doc); err == nil {
				results <- rid
			} else if errs.CodeOf(err) != errs.Conflict {
				t.Errorf("submit: %v", err)
			}
		}()
	}
	wg.Wait()
	if len(results) != 1 {
		t.Fatalf("pengajuan berhasil = %d, ingin 1", len(results))
	}
	rid := <-results

	s = open()
	d, err := s.Document(doc)
	want(t, err, "")
	if d.Seller != seller || d.ContentType != "image/png" || !slices.Equal(d.Data, []byte{0, 1, 2}) {
		t.Fatalf("dokumen = %+v", d)
	}
	if s.StatusOf(seller) != Pending || s.StatusOf(other) != Unverified {
		t.Fatal("status salah")
	}
	if !slices.ContainsFunc(s.List(Pending), func(r Request) bool { return r.ID == rid && r.EvidenceURL == "/doc/"+doc }) {
		t.Fatal("pengajuan tidak ada di daftar")
	}
	want(t, s.Reject(rid, "admin", " "), errs.Invalid)
	want(t, s.Reject(rid, "admin", "buram"), "")
	want(t, s.Approve(rid, "admin"), errs.Conflict)
	want(t, s.Approve("zz", "admin"), errs.NotFound)

	time.Sleep(5 * time.Millisecond) // kolom waktu berpresisi milidetik
	second, err := s.Submit(seller, "/doc/dua")
	want(t, err, "")
	want(t, s.Approve(second, "admin"), "")
	if got := s.ApprovedSellers([]string{other, seller}); !slices.Equal(got, []string{seller}) {
		t.Fatalf("terverifikasi = %v", got)
	}

	doc2, err := s.UploadDocument(seller, "image/jpeg", []byte{3})
	want(t, err, "")
	want(t, s.RemoveDocument(doc2), "")
	_, err = s.Document(doc2)
	want(t, err, errs.NotFound)
	want(t, s.RemoveDocuments(seller), "")
	_, err = s.Document(doc)
	want(t, err, errs.NotFound)
}

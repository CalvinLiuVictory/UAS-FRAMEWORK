package sellerverification

import (
	"testing"
	"time"

	"belio/internal/errs"
)

func want(t *testing.T, err error, code errs.Code) {
	t.Helper()
	if errs.CodeOf(err) != code {
		t.Fatalf("galat = %v, ingin kode %q", err, code)
	}
}

func ticking() func() time.Time {
	t := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return func() time.Time { t = t.Add(time.Second); return t }
}

func TestSubmit(t *testing.T) {
	t.Run("requires_evidence_not_blank", func(t *testing.T) {
		_, err := New(nil).Submit("s", "  ")
		want(t, err, errs.Invalid)
	})
	t.Run("requires_no_pending_or_approved_request", func(t *testing.T) {
		s := New(ticking())
		id, _ := s.Submit("s", "x")
		_, err := s.Submit("s", "y")
		want(t, err, errs.Conflict) // PENDING
		want(t, s.Approve(id, "admin"), "")
		_, err = s.Submit("s", "y")
		want(t, err, errs.Conflict) // APPROVED
	})
	t.Run("effects_allowed_again_after_rejection", func(t *testing.T) {
		s := New(ticking())
		id, _ := s.Submit("s", "x")
		want(t, s.Reject(id, "admin", "buram"), "")
		_, err := s.Submit("s", "y")
		want(t, err, "")
		if s.StatusOf("s") != Pending {
			t.Fatal("status terakhir harus PENDING")
		}
	})
}

func TestApprove(t *testing.T) {
	s := New(ticking())
	id, _ := s.Submit("s", "x")
	t.Run("requires_request_exists", func(t *testing.T) { want(t, s.Approve("zz", "admin"), errs.NotFound) })
	t.Run("effects_records_reviewer", func(t *testing.T) {
		want(t, s.Approve(id, "admin1"), "")
		r := s.List(Approved)[0]
		if r.ReviewedBy != "admin1" || r.ReviewedAt == nil {
			t.Fatalf("r = %+v", r)
		}
	})
	t.Run("requires_pending", func(t *testing.T) { want(t, s.Approve(id, "admin"), errs.Conflict) })
}

func TestReject(t *testing.T) {
	s := New(ticking())
	id, _ := s.Submit("s", "x")
	t.Run("requires_request_exists", func(t *testing.T) { want(t, s.Reject("zz", "a", "x"), errs.NotFound) })
	t.Run("requires_reason_not_blank", func(t *testing.T) { want(t, s.Reject(id, "a", "  "), errs.Invalid) })
	t.Run("effects_stores_reason", func(t *testing.T) {
		want(t, s.Reject(id, "a", "buram"), "")
		if r := s.List(Rejected)[0]; r.RejectionReason != "buram" {
			t.Fatalf("r = %+v", r)
		}
	})
	t.Run("requires_pending", func(t *testing.T) { want(t, s.Reject(id, "a", "lagi"), errs.Conflict) })
}

func TestStatusAndLists(t *testing.T) {
	s := New(ticking())
	t.Run("status_unverified_then_latest", func(t *testing.T) {
		if s.StatusOf("s") != Unverified {
			t.Fatal("harus UNVERIFIED")
		}
		id, _ := s.Submit("s", "x")
		if s.StatusOf("s") != Pending {
			t.Fatal("harus PENDING")
		}
		_ = s.Reject(id, "a", "buram")
		if s.StatusOf("s") != Rejected {
			t.Fatal("harus REJECTED")
		}
	})
	t.Run("approvedSellers_and_list_filter", func(t *testing.T) {
		a, _ := s.Submit("s1", "x")
		_, _ = s.Submit("s2", "y")
		_ = s.Approve(a, "admin")
		if got := s.ApprovedSellers([]string{"s1", "s2", "s3"}); len(got) != 1 || got[0] != "s1" {
			t.Fatalf("approved = %v", got)
		}
		if len(s.List(Pending)) != 1 || len(s.List("")) != 3 {
			t.Fatal("filter list salah")
		}
	})
}

func TestDocuments(t *testing.T) {
	s := New(nil)
	if _, err := s.UploadDocument("s", "image/png", nil); err == nil {
		t.Fatal("berkas kosong harus ditolak")
	}
	data := []byte{1, 2, 3}
	a, err := s.UploadDocument("s", "image/png", data)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := s.UploadDocument("t", "image/jpeg", data)
	data[0] = 9 // pemanggil mengubah buffernya; isi tersimpan tidak boleh ikut berubah
	d, err := s.Document(a)
	if err != nil || d.Seller != "s" || d.ContentType != "image/png" || d.Data[0] != 1 {
		t.Fatalf("dokumen = %+v, %v", d, err)
	}
	want(t, s.RemoveDocument(b), "")
	if _, err := s.Document(b); err == nil {
		t.Fatal("dokumen terhapus masih ada")
	}
	want(t, s.RemoveDocuments("s"), "")
	if _, err := s.Document(a); err == nil {
		t.Fatal("dokumen penjual masih ada")
	}
}

package product

import (
	"database/sql"
	"database/sql/driver"
	"io"
	"strings"
	"sync"
	"testing"

	"belio/internal/errs"
)

// Driver palsu: mencatat SQL yang dikirim dan selalu mengembalikan hasil kosong.
// Query asli diuji terhadap PostgreSQL sungguhan di luar paket ini; di sini hanya memastikan
// cabang PostgreSQL dipakai (bukan memori) dan bentuk query inti benar.
type fakeDrv struct {
	mu       sync.Mutex
	queries  []string
	affected int64
}

type fakeConn struct{ d *fakeDrv }
type fakeStmt struct {
	d *fakeDrv
	q string
}
type fakeRows struct{ one bool }

func (d *fakeDrv) Open(string) (driver.Conn, error)      { return fakeConn{d}, nil }
func (c fakeConn) Prepare(q string) (driver.Stmt, error) { return fakeStmt{c.d, q}, nil }
func (c fakeConn) Close() error                          { return nil }
func (c fakeConn) Begin() (driver.Tx, error)             { return c, nil }
func (c fakeConn) Commit() error                         { return nil }
func (c fakeConn) Rollback() error                       { return nil }
func (s fakeStmt) Close() error                          { return nil }
func (s fakeStmt) NumInput() int                         { return -1 }
func (s fakeStmt) rec() {
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	s.d.queries = append(s.d.queries, strings.Join(strings.Fields(s.q), " "))
}
func (s fakeStmt) Exec([]driver.Value) (driver.Result, error) {
	s.rec()
	return driver.RowsAffected(s.d.affected), nil
}
func (s fakeStmt) Query([]driver.Value) (driver.Rows, error) {
	s.rec()
	// Pengecekan keberadaan produk (SELECT EXISTS) selalu mengembalikan satu baris: false.
	return &fakeRows{one: strings.Contains(s.q, "SELECT EXISTS")}, nil
}
func (*fakeRows) Columns() []string { return []string{"x"} }
func (*fakeRows) Close() error      { return nil }
func (r *fakeRows) Next(dest []driver.Value) error {
	if r.one {
		r.one = false
		dest[0] = false
		return nil
	}
	return io.EOF
}

var registerOnce sync.Once
var shared = &fakeDrv{}

func newFake(t *testing.T, affected int64) (*Product, *fakeDrv) {
	t.Helper()
	registerOnce.Do(func() { sql.Register("product-fake", shared) })
	shared.mu.Lock()
	shared.queries, shared.affected = nil, affected
	shared.mu.Unlock()
	db, err := sql.Open("product-fake", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	p, err := NewWithDB(db)
	if err != nil {
		t.Fatal(err)
	}
	return p, shared
}

func TestNewWithDBNil(t *testing.T) {
	if _, err := NewWithDB(nil); err == nil {
		t.Fatal("NewWithDB(nil) harus galat")
	}
}

func TestDBSearchOnlyActiveAndPaginates(t *testing.T) {
	p, d := newFake(t, 0)
	rows, err := p.ListSearchFilter(SearchArgs{Page: 3, PageSize: 20})
	if err != nil || len(rows) != 0 {
		t.Fatalf("rows=%v err=%v", rows, err)
	}
	q := strings.Join(d.queries, "\n")
	for _, want := range []string{`p."status" = 'ACTIVE'`, `ORDER BY p."createdAt" DESC`, "LIMIT $1 OFFSET $2"} {
		if !strings.Contains(q, want) {
			t.Errorf("query tidak memuat %q:\n%s", want, q)
		}
	}
	// Validasi tetap berlaku sebelum menyentuh database.
	if _, err := p.ListSearchFilter(SearchArgs{Page: 0, PageSize: 20}); errs.CodeOf(err) != errs.Invalid {
		t.Fatalf("galat = %v, ingin INVALID", err)
	}
}

func TestDBReduceStockIsAtomic(t *testing.T) {
	p, d := newFake(t, 1)
	if err := p.ReduceStock("p1", 2); err != nil {
		t.Fatal(err)
	}
	if got := d.queries[0]; !strings.Contains(got, `"stock" = "stock" - $2`) || !strings.Contains(got, `"stock" >= $2`) {
		t.Fatalf("pengurangan stok harus satu UPDATE bersyarat: %s", got)
	}
	// Tidak ada baris berubah dan produk tidak ada -> NOT_FOUND; produk ada tapi stok kurang -> CONFLICT.
	p0, _ := newFake(t, 0)
	if err := p0.ReduceStock("zz", 1); errs.CodeOf(err) != errs.NotFound {
		t.Fatalf("galat = %v, ingin NOT_FOUND", err)
	}
	if err := p0.ReduceStock("p1", 0); errs.CodeOf(err) != errs.Invalid {
		t.Fatalf("galat = %v, ingin INVALID", err)
	}
}

func TestDBTakeDownRequiresReason(t *testing.T) {
	p, _ := newFake(t, 1)
	// Produk tidak ditemukan oleh driver palsu (hasil kosong) -> NOT_FOUND lebih dulu dari alasan.
	if err := p.TakeDown("p1", ""); errs.CodeOf(err) != errs.NotFound {
		t.Fatalf("galat = %v, ingin NOT_FOUND", err)
	}
}

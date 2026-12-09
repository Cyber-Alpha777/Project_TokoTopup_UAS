package voucher

import (
	"context"
	"errors"
	"testing"
	"time"
	"os"
	
	"github.com/jackc/pgx/v5/pgxpool"
)

// Tes tanpa database: hanya logika murni dan validasi sebelum query.

func TestDiscountFor(t *testing.T) {
	cases := []struct {
		name         string
		v            Voucher
		amount, want int64
	}{
		{"effects/nominal tidak bergantung nilai pembelian", Voucher{Discount: 5000}, 20000, 5000},
		{"effects/persen di bawah batas maksimal", Voucher{Percent: 10, MaxDiscount: 5000}, 20000, 2000},
		{"effects/persen terkena batas maksimal", Voucher{Percent: 50, MaxDiscount: 5000}, 100000, 5000},
		{"effects/persen dibulatkan ke bawah", Voucher{Percent: 5, MaxDiscount: 9999}, 1555, 77},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.v.DiscountFor(c.amount); got != c.want {
				t.Fatalf("got %d want %d", got, c.want)
			}
		})
	}
}

func TestCreateRejectsInvalidSpec(t *testing.T) {
	c := NewConcept(nil)
	future, past := time.Now().Add(time.Hour), time.Now().Add(-time.Hour)
	cases := []struct {
		name string
		spec Spec
	}{
		{"requires/ada aturan potongan", Spec{Code: "ABC", Quota: 1, ExpiresAt: future}},
		{"requires/nominal dan persen tidak bersamaan", Spec{Code: "ABC", Discount: 1000, Percent: 10, MaxDiscount: 1000, Quota: 1, ExpiresAt: future}},
		{"requires/persen wajib punya batas maksimal", Spec{Code: "ABC", Percent: 10, Quota: 1, ExpiresAt: future}},
		{"requires/persen paling besar 100", Spec{Code: "ABC", Percent: 101, MaxDiscount: 1000, Quota: 1, ExpiresAt: future}},
		{"requires/minimal pembelian tidak negatif", Spec{Code: "ABC", Discount: 1000, MinAmount: -1, Quota: 1, ExpiresAt: future}},
		{"requires/quota lebih dari 0", Spec{Code: "ABC", Discount: 1000, Quota: 0, ExpiresAt: future}},
		{"requires/belum kedaluwarsa", Spec{Code: "ABC", Discount: 1000, Quota: 1, ExpiresAt: past}},
		{"requires/kode minimal 3 karakter", Spec{Code: "AB", Discount: 1000, Quota: 1, ExpiresAt: future}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := c.Create(context.Background(), tc.spec); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("err=%v", err)
			}
		})
	}
}

func TestNormalizeCode(t *testing.T) {
	if got := NormalizeCode("  hemat10 "); got != "HEMAT10" {
		t.Fatalf("got %q", got)
	}
}

func newVoucherTestConcept(t *testing.T) *Concept {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL belum di-set")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
	})

	return NewConcept(tx)
}

func TestCreateVoucherSuccess(t *testing.T) {
	ctx := context.Background()
	c := newVoucherTestConcept(t)

	v, err := c.Create(ctx, Spec{
		Code:      "TESTCREATE01",
		Discount:  1000,
		Quota:     5,
		MinAmount: 0,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	})

	if err != nil {
		t.Fatalf("Create gagal: %v", err)
	}

	if v.Code != "TESTCREATE01" {
		t.Errorf("Code = %q, ingin %q", v.Code, "TESTCREATE01")
	}

	if v.Quota != 5 {
		t.Errorf("Quota = %d, ingin 5", v.Quota)
	}
}

func TestCreateVoucherDuplicate(t *testing.T) {
	ctx := context.Background()
	c := newVoucherTestConcept(t)

	spec := Spec{
		Code:      "TESTDUPLICATE01",
		Discount:  1000,
		Quota:     5,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	if _, err := c.Create(ctx, spec); err != nil {
		t.Fatalf("Create pertama gagal: %v", err)
	}

	_, err := c.Create(ctx, spec)
	if !errors.Is(err, ErrCodeTaken) {
		t.Errorf("ingin ErrCodeTaken, mendapat %v", err)
	}
}
func TestRedeemVoucherSuccess(t *testing.T) {
	ctx := context.Background()
	c := newVoucherTestConcept(t)

	_, err := c.Create(ctx, Spec{
		Code:      "TESTREDEEM01",
		Discount:  2000,
		Quota:     3,
		MinAmount: 10000,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("Create gagal: %v", err)
	}

	discount, err := c.Redeem(ctx, "TESTREDEEM01", 101, 9001, 20000)
	if err != nil {
		t.Fatalf("Redeem gagal: %v", err)
	}

	if discount != 2000 {
		t.Errorf("discount = %d, ingin 2000", discount)
	}

	ok, err := c.HasRedemption(ctx, 9001)
	if err != nil {
		t.Fatalf("HasRedemption gagal: %v", err)
	}
	if !ok {
		t.Error("redemption seharusnya tercatat")
	}
}

func TestRedeemVoucherNotFound(t *testing.T) {
	ctx := context.Background()
	c := newVoucherTestConcept(t)

	_, err := c.Redeem(ctx, "TIDAKADA999", 101, 9002, 20000)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("ingin ErrNotFound, mendapat %v", err)
	}
}
func TestReleaseVoucher(t *testing.T) {
	ctx := context.Background()
	c := newVoucherTestConcept(t)

	_, err := c.Create(ctx, Spec{
		Code:      "TESTRELEASE01",
		Discount:  1000,
		Quota:     2,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.Redeem(ctx, "TESTRELEASE01", 101, 9101, 20000); err != nil {
		t.Fatal(err)
	}

	if err := c.Release(ctx, 9101); err != nil {
		t.Fatalf("Release gagal: %v", err)
	}

	ok, err := c.HasRedemption(ctx, 9101)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("redemption seharusnya sudah dihapus")
	}

	v, err := c.q.GetVoucherByCode(ctx, "TESTRELEASE01")
	if err != nil {
		t.Fatal(err)
	}
	if v.Quota != 2 {
		t.Errorf("quota = %d, ingin 2 setelah release", v.Quota)
	}
}

func TestReleaseWithoutRedemption(t *testing.T) {
	c := newVoucherTestConcept(t)

	err := c.Release(context.Background(), 999999)
	if !errors.Is(err, ErrNoRedemption) {
		t.Errorf("ingin ErrNoRedemption, mendapat %v", err)
	}
}

func TestListVouchers(t *testing.T) {
	ctx := context.Background()
	c := newVoucherTestConcept(t)

	_, err := c.Create(ctx, Spec{
		Code:      "TESTLIST001",
		Discount:  1000,
		Quota:     2,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	items, total, err := c.List(ctx, 10, 0)
	if err != nil {
		t.Fatalf("List gagal: %v", err)
	}
	if total < 1 {
		t.Errorf("total = %d, ingin minimal 1", total)
	}
	if len(items) < 1 {
		t.Error("seharusnya ada minimal satu voucher")
	}
}

func TestUsableByOwner(t *testing.T) {
	ctx := context.Background()
	c := newVoucherTestConcept(t)

	owner := int64(701)
	_, err := c.Create(ctx, Spec{
		Code:      "TESTOWNER001",
		Discount:  1000,
		Quota:     2,
		ExpiresAt: time.Now().Add(24 * time.Hour),
		Owner:     &owner,
	})
	if err != nil {
		t.Fatal(err)
	}

	items, err := c.UsableByOwner(ctx, owner)
	if err != nil {
		t.Fatalf("UsableByOwner gagal: %v", err)
	}

	found := false
	for _, v := range items {
		if v.Code == "TESTOWNER001" {
			found = true
			break
		}
	}
	if !found {
		t.Error("voucher aktif milik owner seharusnya ditemukan")
	}
}

func TestRedeemInactiveVoucher(t *testing.T) {
	ctx := context.Background()
	c := newVoucherTestConcept(t)

	_, err := c.Create(ctx, Spec{
		Code:      "INACTIVE01",
		Discount:  1000,
		Quota:     5,
		MinAmount: 0,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("Create gagal: %v", err)
	}

	_, err = c.q.db.Exec(ctx,
		`UPDATE vouchers SET active = false WHERE code = $1`,
		"INACTIVE01",
	)
	if err != nil {
		t.Fatalf("Gagal menonaktifkan voucher: %v", err)
	}
// new
	_, err = c.Redeem(ctx, "INACTIVE01", 1001, 2001, 10000)
	if !errors.Is(err, ErrInactive) {
		t.Fatalf("expected ErrInactive, got %v", err)
	}
}

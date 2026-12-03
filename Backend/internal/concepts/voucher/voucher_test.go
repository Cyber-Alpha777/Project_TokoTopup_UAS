package voucher

import (
	"context"
	"errors"
	"testing"
	"time"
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

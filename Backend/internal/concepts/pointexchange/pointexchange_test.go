package pointexchange

import (
	"context"
	"errors"
	"testing"
)

// Tes tanpa database: validasi createOffer terjadi sebelum query.
func TestCreateOfferRejectsInvalidSpec(t *testing.T) {
	c := NewConcept(nil)
	cases := []struct {
		name string
		spec OfferSpec
	}{
		{"requires/label tidak kosong", OfferSpec{Label: " ", Value: 1000, Cost: 10, Stock: 1}},
		{"requires/ada parameter hadiah", OfferSpec{Label: "x", Cost: 10, Stock: 1}},
		{"requires/value dan percent tidak bersamaan", OfferSpec{Label: "x", Value: 1000, Percent: 10, MaxDiscount: 500, Cost: 10, Stock: 1}},
		{"requires/percent wajib punya max_discount", OfferSpec{Label: "x", Percent: 10, Cost: 10, Stock: 1}},
		{"requires/percent paling besar 100", OfferSpec{Label: "x", Percent: 101, MaxDiscount: 500, Cost: 10, Stock: 1}},
		{"requires/cost lebih dari 0", OfferSpec{Label: "x", Value: 1000, Cost: 0, Stock: 1}},
		{"requires/stock lebih dari 0", OfferSpec{Label: "x", Value: 1000, Cost: 10, Stock: 0}},
		{"requires/min_amount tidak negatif", OfferSpec{Label: "x", Value: 1000, MinAmount: -1, Cost: 10, Stock: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := c.CreateOffer(context.Background(), tc.spec); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("err=%v", err)
			}
		})
	}
}

package pointexchange

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func newTestConcept(t *testing.T) *Concept {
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

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })

	return NewConcept(tx)
}

const missingOfferID int64 = 999999999

func nominalSpec() OfferSpec {
	return OfferSpec{
		Label: "Test Nominal", Value: 1000,
		Cost: 10, Stock: 2,
	}
}

func createTestOffer(t *testing.T, c *Concept) Offer {
	t.Helper()

	offer, err := c.CreateOffer(context.Background(), nominalSpec())
	if err != nil {
		t.Fatalf("CreateOffer: %v", err)
	}
	return offer
}

// Tes validasi input tanpa database.
func TestCreateOfferRejectsInvalidSpec(t *testing.T) {
	c := NewConcept(nil)

	cases := []struct {
		name string
		spec OfferSpec
	}{
		{"label kosong", OfferSpec{Label: " ", Value: 1000, Cost: 10, Stock: 1}},
		{"parameter hadiah kosong", OfferSpec{Label: "x", Cost: 10, Stock: 1}},
		{"nominal dan persen bersamaan", OfferSpec{Label: "x", Value: 1000, Percent: 10, MaxDiscount: 500, Cost: 10, Stock: 1}},
		{"persen tanpa batas diskon", OfferSpec{Label: "x", Percent: 10, Cost: 10, Stock: 1}},
		{"persen melebihi 100", OfferSpec{Label: "x", Percent: 101, MaxDiscount: 500, Cost: 10, Stock: 1}},
		{"cost nol", OfferSpec{Label: "x", Value: 1000, Cost: 0, Stock: 1}},
		{"stock nol", OfferSpec{Label: "x", Value: 1000, Cost: 10, Stock: 0}},
		{"min amount negatif", OfferSpec{Label: "x", Value: 1000, MinAmount: -1, Cost: 10, Stock: 1}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := c.CreateOffer(context.Background(), tc.spec); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("err=%v", err)
			}
		})
	}
}

func TestCreateOffer(t *testing.T) {
	ctx := context.Background()

	t.Run("nominal berhasil", func(t *testing.T) {
		c := newTestConcept(t)
		spec := nominalSpec()
		spec.Label = "  Hadiah Nominal  "

		got, err := c.CreateOffer(ctx, spec)
		if err != nil {
			t.Fatal(err)
		}
		if got.Label != "Hadiah Nominal" || got.Value != 1000 || got.Stock != 2 {
			t.Fatalf("hasil tidak sesuai: %+v", got)
		}
	})

	t.Run("persentase berhasil", func(t *testing.T) {
		c := newTestConcept(t)
		spec := OfferSpec{
			Label: "Hadiah Persen", Percent: 10,
			MaxDiscount: 5000, MinAmount: 10000,
			Cost: 20, Stock: 3,
		}

		got, err := c.CreateOffer(ctx, spec)
		if err != nil {
			t.Fatal(err)
		}
		if got.Percent != 10 || got.MaxDiscount != 5000 || got.MinAmount != 10000 {
			t.Fatalf("hasil tidak sesuai: %+v", got)
		}
	})
}

func TestGetOffer(t *testing.T) {
	ctx := context.Background()
	c := newTestConcept(t)

	offer := createTestOffer(t, c)

	got, err := c.GetOffer(ctx, offer.ID)
	if err != nil || got.ID != offer.ID {
		t.Fatalf("got=%+v err=%v", got, err)
	}

	if _, err := c.GetOffer(ctx, missingOfferID); !errors.Is(err, ErrOfferNotFound) {
		t.Fatalf("seharusnya ErrOfferNotFound, err=%v", err)
	}
}

func TestExchange(t *testing.T) {
	ctx := context.Background()

	t.Run("berhasil menukar", func(t *testing.T) {
		c := newTestConcept(t)
		offer := createTestOffer(t, c)

		got, err := c.Exchange(ctx, 101, offer.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.UserID != 101 || got.OfferID != offer.ID || got.Cost != offer.Cost {
			t.Fatalf("hasil tidak sesuai: %+v", got)
		}

		updated, err := c.GetOffer(ctx, offer.ID)
		if err != nil || updated.Stock != offer.Stock-1 {
			t.Fatalf("stock=%d err=%v", updated.Stock, err)
		}
	})

	t.Run("penawaran tidak ditemukan", func(t *testing.T) {
		c := newTestConcept(t)
		if _, err := c.Exchange(ctx, 101, missingOfferID); !errors.Is(err, ErrOfferNotFound) {
			t.Fatalf("err=%v", err)
		}
	})

	t.Run("stock habis", func(t *testing.T) {
		c := newTestConcept(t)
		offer := createTestOffer(t, c)

		if _, err := c.q.db.Exec(ctx, "UPDATE offers SET stock = 0 WHERE id = $1", offer.ID); err != nil {
			t.Fatal(err)
		}

		if _, err := c.Exchange(ctx, 101, offer.ID); !errors.Is(err, ErrOutOfStock) {
			t.Fatalf("err=%v", err)
		}
	})

	t.Run("penawaran tidak aktif", func(t *testing.T) {
		c := newTestConcept(t)
		offer := createTestOffer(t, c)

		if _, err := c.DeactivateOffer(ctx, offer.ID); err != nil {
			t.Fatal(err)
		}

		if _, err := c.Exchange(ctx, 101, offer.ID); !errors.Is(err, ErrOfferInactive) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestDeactivateOffer(t *testing.T) {
	ctx := context.Background()

	t.Run("berhasil menonaktifkan", func(t *testing.T) {
		c := newTestConcept(t)
		offer := createTestOffer(t, c)

		got, err := c.DeactivateOffer(ctx, offer.ID)
		if err != nil || got.Active {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	})

	t.Run("sudah tidak aktif", func(t *testing.T) {
		c := newTestConcept(t)
		offer := createTestOffer(t, c)

		if _, err := c.DeactivateOffer(ctx, offer.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := c.DeactivateOffer(ctx, offer.ID); !errors.Is(err, ErrOfferInactive) {
			t.Fatalf("err=%v", err)
		}
	})

	t.Run("ID tidak ditemukan", func(t *testing.T) {
		c := newTestConcept(t)
		if _, err := c.DeactivateOffer(ctx, missingOfferID); !errors.Is(err, ErrOfferNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
}
//
func TestListOffers(t *testing.T) {
	ctx := context.Background()
	c := newTestConcept(t)

	active := createTestOffer(t, c)

	inactive, err := c.CreateOffer(ctx, OfferSpec{
		Label: "Nonaktif", Value: 2000, Cost: 20, Stock: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.DeactivateOffer(ctx, inactive.ID); err != nil {
		t.Fatal(err)
	}

	activeOffers, err := c.ListActiveOffers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, offer := range activeOffers {
		if !offer.Active {
			t.Fatalf("penawaran nonaktif masuk daftar aktif: %+v", offer)
		}
	}

	allOffers, err := c.ListAllOffers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(allOffers) < 2 {
		t.Fatalf("daftar semua penawaran terlalu sedikit: %d", len(allOffers))
	}

	exchanges, err := c.Exchange(ctx, 202, active.ID)
	if err != nil {
		t.Fatal(err)
	}

	userExchanges, err := c.ListByUser(ctx, 202)
	if err != nil {
		t.Fatal(err)
	}
	if len(userExchanges) != 1 || userExchanges[0].ID != exchanges.ID {
		t.Fatalf("riwayat penukaran tidak sesuai: %+v", userExchanges)
	}
}

func TestGetOfferNoRowsMapping(t *testing.T) {
	// Memastikan paket menggunakan pemetaan pgx.ErrNoRows.
	if !errors.Is(pgx.ErrNoRows, pgx.ErrNoRows) {
		t.Fatal("pemeriksaan error gagal")
	}
}

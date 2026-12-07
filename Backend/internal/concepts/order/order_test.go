package order

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// newConcept membuat Concept di atas transaksi yang di-rollback saat tes selesai.
func newConcept(t *testing.T) *Concept {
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

// buyer_id dan product_id hanyalah referensi ID (tanpa foreign key), jadi cukup angka bebas.
const (
	missingID = int64(999999999)
	buyerA    = int64(700001)
	productA  = int64(700002)
)

func create(t *testing.T, c *Concept, price int64) Order {
	t.Helper()
	o, err := c.Create(context.Background(), buyerA, productA, "12345678", "", price)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestCreate(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/order baru berstatus pending dan createdAt tercatat", func(t *testing.T) {
		c := newConcept(t)
		o, err := c.Create(ctx, buyerA, productA, "12345678", "2201", 10000)
		if err != nil {
			t.Fatal(err)
		}
		if o.Status != StatusPending || o.Price != 10000 || o.BuyerID != buyerA || o.ProductID != productA ||
			o.InGameID != "12345678" || !o.ZoneID.Valid || o.ZoneID.String != "2201" || !o.CreatedAt.Valid {
			t.Fatalf("o=%+v", o)
		}
	})
	t.Run("effects/zone kosong disimpan sebagai NULL", func(t *testing.T) {
		c := newConcept(t)
		o := create(t, c, 5000)
		if o.ZoneID.Valid {
			t.Fatalf("zone seharusnya NULL: %+v", o.ZoneID)
		}
	})
	t.Run("requires/price lebih dari 0", func(t *testing.T) {
		c := newConcept(t)
		for _, price := range []int64{0, -5} {
			if _, err := c.Create(ctx, buyerA, productA, "12345678", "", price); !errors.Is(err, ErrInvalidPrice) {
				t.Fatalf("price=%d err=%v", price, err)
			}
		}
	})
}

func TestMarkSending(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/status jadi sending", func(t *testing.T) {
		c := newConcept(t)
		o := create(t, c, 10000)
		got, err := c.MarkSending(ctx, o.ID)
		if err != nil || got.Status != StatusSending {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	})
	t.Run("requires/status pending", func(t *testing.T) {
		c := newConcept(t)
		o := create(t, c, 10000)
		_, _ = c.MarkSending(ctx, o.ID)
		if _, err := c.MarkSending(ctx, o.ID); !errors.Is(err, ErrNotPending) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/order ada", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.MarkSending(ctx, missingID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestMarkCompleted(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/status jadi completed", func(t *testing.T) {
		c := newConcept(t)
		o := create(t, c, 10000)
		_, _ = c.MarkSending(ctx, o.ID)
		got, err := c.MarkCompleted(ctx, o.ID)
		if err != nil || got.Status != StatusCompleted {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	})
	t.Run("requires/status sending", func(t *testing.T) {
		c := newConcept(t)
		o := create(t, c, 10000) // masih pending
		if _, err := c.MarkCompleted(ctx, o.ID); !errors.Is(err, ErrNotSending) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/order ada", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.MarkCompleted(ctx, missingID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestCancel(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/status jadi cancelled", func(t *testing.T) {
		c := newConcept(t)
		o := create(t, c, 10000)
		got, err := c.Cancel(ctx, o.ID)
		if err != nil || got.Status != StatusCancelled {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	})
	t.Run("requires/status pending: order sending tidak bisa dibatalkan", func(t *testing.T) {
		c := newConcept(t)
		o := create(t, c, 10000)
		_, _ = c.MarkSending(ctx, o.ID)
		if _, err := c.Cancel(ctx, o.ID); !errors.Is(err, ErrNotPending) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/status pending: order cancelled tidak bisa dibatalkan lagi", func(t *testing.T) {
		c := newConcept(t)
		o := create(t, c, 10000)
		_, _ = c.Cancel(ctx, o.ID)
		if _, err := c.Cancel(ctx, o.ID); !errors.Is(err, ErrNotPending) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/order ada", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.Cancel(ctx, missingID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestApplyDiscount(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/price berkurang sebesar discount", func(t *testing.T) {
		c := newConcept(t)
		o := create(t, c, 10000)
		got, err := c.ApplyDiscount(ctx, o.ID, 2500)
		if err != nil || got.Price != 7500 {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	})
	t.Run("requires/discount lebih dari 0", func(t *testing.T) {
		c := newConcept(t)
		o := create(t, c, 10000)
		for _, d := range []int64{0, -1} {
			if _, err := c.ApplyDiscount(ctx, o.ID, d); !errors.Is(err, ErrInvalidDiscount) {
				t.Fatalf("discount=%d err=%v", d, err)
			}
		}
	})
	t.Run("requires/discount kurang dari price", func(t *testing.T) {
		c := newConcept(t)
		o := create(t, c, 10000)
		for _, d := range []int64{10000, 20000} {
			if _, err := c.ApplyDiscount(ctx, o.ID, d); !errors.Is(err, ErrInvalidDiscount) {
				t.Fatalf("discount=%d err=%v", d, err)
			}
		}
		got, _ := c.Get(ctx, o.ID)
		if got.Price != 10000 {
			t.Fatalf("harga tidak boleh berubah saat ditolak: %d", got.Price)
		}
	})
	t.Run("requires/status pending", func(t *testing.T) {
		c := newConcept(t)
		o := create(t, c, 10000)
		_, _ = c.MarkSending(ctx, o.ID)
		if _, err := c.ApplyDiscount(ctx, o.ID, 1000); !errors.Is(err, ErrNotPending) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/order ada", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.ApplyDiscount(ctx, missingID, 1000); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestGet(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/order ditemukan", func(t *testing.T) {
		c := newConcept(t)
		o := create(t, c, 10000)
		got, err := c.Get(ctx, o.ID)
		if err != nil || got.ID != o.ID {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	})
	t.Run("requires/order ada", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.Get(ctx, missingID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err=%v", err)
		}
		if _, err := c.GetForUpdate(ctx, missingID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("GetForUpdate err=%v", err)
		}
	})
}

func TestListByBuyer(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/terbaru dulu, filter status, dan paginasi", func(t *testing.T) {
		c := newConcept(t)
		first := create(t, c, 1000)
		_ = create(t, c, 2000)
		third := create(t, c, 3000)
		_, _ = c.MarkSending(ctx, first.ID)

		// created_at sama dalam satu transaksi, urutan jatuh ke id DESC
		list, total, err := c.ListByBuyer(ctx, buyerA, "", 2, 0)
		if err != nil || total != 3 || len(list) != 2 || list[0].ID != third.ID {
			t.Fatalf("list=%+v total=%d err=%v", list, total, err)
		}
		rest, _, err := c.ListByBuyer(ctx, buyerA, "", 2, 2)
		if err != nil || len(rest) != 1 {
			t.Fatalf("rest=%+v err=%v", rest, err)
		}
		pending, totalPending, err := c.ListByBuyer(ctx, buyerA, StatusPending, 10, 0)
		if err != nil || totalPending != 2 || len(pending) != 2 {
			t.Fatalf("pending=%+v total=%d err=%v", pending, totalPending, err)
		}
	})
	t.Run("effects/hanya order milik pembeli itu", func(t *testing.T) {
		c := newConcept(t)
		_ = create(t, c, 1000)
		list, total, err := c.ListByBuyer(ctx, buyerA+1, "", 10, 0)
		if err != nil || total != 0 || len(list) != 0 {
			t.Fatalf("list=%+v total=%d err=%v", list, total, err)
		}
	})
}

func TestListAll(t *testing.T) {
	ctx := context.Background()
	c := newConcept(t)
	_, before, err := c.ListAll(ctx, StatusPending, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	_ = create(t, c, 1000)
	cancelled := create(t, c, 2000)
	_, _ = c.Cancel(ctx, cancelled.ID)
	_, after, err := c.ListAll(ctx, StatusPending, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if after != before+1 {
		t.Fatalf("before=%d after=%d (hanya 1 order pending baru)", before, after)
	}
}

func TestListPendingByProduct(t *testing.T) {
	ctx := context.Background()
	c := newConcept(t)
	a := create(t, c, 1000)
	b := create(t, c, 2000)
	gone := create(t, c, 3000)
	_, _ = c.Cancel(ctx, gone.ID)
	list, err := c.ListPendingByProduct(ctx, productA)
	if err != nil || len(list) != 2 || list[0].ID != a.ID || list[1].ID != b.ID {
		t.Fatalf("list=%+v err=%v", list, err)
	}
}

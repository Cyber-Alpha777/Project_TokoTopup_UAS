package payment

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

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

// order_id hanyalah referensi ID (tanpa foreign key), jadi cukup angka bebas.
const (
	orderRef  = int64(800001)
	missingID = int64(999999999)
)

func initiate(t *testing.T, c *Concept, order int64, amount int64) Payment {
	t.Helper()
	p, err := c.Initiate(context.Background(), order, "QRIS", amount)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestInitiate(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/payment baru berstatus waiting", func(t *testing.T) {
		c := newConcept(t)
		p, err := c.Initiate(ctx, orderRef, "DANA", 15000)
		if err != nil {
			t.Fatal(err)
		}
		if p.Status != StatusWaiting || p.OrderID != orderRef || p.Method != "DANA" || p.Amount != 15000 || p.PaidAt.Valid {
			t.Fatalf("p=%+v", p)
		}
	})
	t.Run("requires/amount lebih dari 0", func(t *testing.T) {
		c := newConcept(t)
		for _, amount := range []int64{0, -1} {
			if _, err := c.Initiate(ctx, orderRef, "QRIS", amount); !errors.Is(err, ErrInvalidAmount) {
				t.Fatalf("amount=%d err=%v", amount, err)
			}
		}
	})
}

func TestConfirm(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/status success dan paidAt tersimpan", func(t *testing.T) {
		c := newConcept(t)
		p := initiate(t, c, orderRef, 10000)
		got, err := c.Confirm(ctx, p.ID)
		if err != nil || got.Status != StatusSuccess || !got.PaidAt.Valid {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	})
	t.Run("requires/status waiting: tidak bisa dikonfirmasi dua kali", func(t *testing.T) {
		c := newConcept(t)
		p := initiate(t, c, orderRef, 10000)
		_, _ = c.Confirm(ctx, p.ID)
		if _, err := c.Confirm(ctx, p.ID); !errors.Is(err, ErrNotWaiting) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/status waiting: payment failed tidak bisa dikonfirmasi", func(t *testing.T) {
		c := newConcept(t)
		p := initiate(t, c, orderRef, 10000)
		_, _ = c.Fail(ctx, p.ID)
		if _, err := c.Confirm(ctx, p.ID); !errors.Is(err, ErrNotWaiting) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/payment ada", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.Confirm(ctx, missingID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestFail(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/status jadi failed tanpa paidAt", func(t *testing.T) {
		c := newConcept(t)
		p := initiate(t, c, orderRef, 10000)
		got, err := c.Fail(ctx, p.ID)
		if err != nil || got.Status != StatusFailed || got.PaidAt.Valid {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	})
	t.Run("requires/status waiting: payment success tidak bisa digagalkan", func(t *testing.T) {
		c := newConcept(t)
		p := initiate(t, c, orderRef, 10000)
		_, _ = c.Confirm(ctx, p.ID)
		if _, err := c.Fail(ctx, p.ID); !errors.Is(err, ErrNotWaiting) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/status waiting: tidak bisa digagalkan dua kali", func(t *testing.T) {
		c := newConcept(t)
		p := initiate(t, c, orderRef, 10000)
		_, _ = c.Fail(ctx, p.ID)
		if _, err := c.Fail(ctx, p.ID); !errors.Is(err, ErrNotWaiting) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/payment ada", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.Fail(ctx, missingID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestGet(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/payment ditemukan", func(t *testing.T) {
		c := newConcept(t)
		p := initiate(t, c, orderRef, 10000)
		got, err := c.Get(ctx, p.ID)
		if err != nil || got.ID != p.ID {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	})
	t.Run("requires/payment ada", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.Get(ctx, missingID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestListByOrder(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/hanya milik order itu, urut id", func(t *testing.T) {
		c := newConcept(t)
		a := initiate(t, c, orderRef, 1000)
		b := initiate(t, c, orderRef, 1000)
		_ = initiate(t, c, orderRef+1, 1000)
		list, err := c.ListByOrder(ctx, orderRef)
		if err != nil || len(list) != 2 || list[0].ID != a.ID || list[1].ID != b.ID {
			t.Fatalf("list=%+v err=%v", list, err)
		}
	})
	t.Run("effects/ListWaitingByOrder hanya yang waiting", func(t *testing.T) {
		c := newConcept(t)
		waiting := initiate(t, c, orderRef, 1000)
		failed := initiate(t, c, orderRef, 1000)
		done := initiate(t, c, orderRef, 1000)
		_, _ = c.Fail(ctx, failed.ID)
		_, _ = c.Confirm(ctx, done.ID)
		list, err := c.ListWaitingByOrder(ctx, orderRef)
		if err != nil || len(list) != 1 || list[0].ID != waiting.ID {
			t.Fatalf("list=%+v err=%v", list, err)
		}
	})
	t.Run("effects/order tanpa payment menghasilkan daftar kosong", func(t *testing.T) {
		c := newConcept(t)
		list, err := c.ListByOrder(ctx, missingID)
		if err != nil || len(list) != 0 {
			t.Fatalf("list=%+v err=%v", list, err)
		}
	})
}

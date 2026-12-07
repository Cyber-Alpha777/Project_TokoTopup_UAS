package questreward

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

// user_id hanyalah referensi ID (tanpa foreign key), jadi cukup angka bebas.
const (
	userA = int64(910001)
	userB = int64(910002)
)

func TestClaim(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/saldo dibuat bila user belum punya", func(t *testing.T) {
		c := newConcept(t)
		b, err := c.Claim(ctx, userA, 50)
		if err != nil || b.UserID != userA || b.Points != 50 {
			t.Fatalf("b=%+v err=%v", b, err)
		}
	})
	t.Run("effects/saldo bertambah bila sudah ada", func(t *testing.T) {
		c := newConcept(t)
		_, _ = c.Claim(ctx, userA, 50)
		b, err := c.Claim(ctx, userA, 30)
		if err != nil || b.Points != 80 {
			t.Fatalf("b=%+v err=%v", b, err)
		}
	})
	t.Run("effects/saldo tiap user terpisah", func(t *testing.T) {
		c := newConcept(t)
		_, _ = c.Claim(ctx, userA, 50)
		b, err := c.Claim(ctx, userB, 10)
		if err != nil || b.Points != 10 {
			t.Fatalf("b=%+v err=%v", b, err)
		}
	})
	t.Run("requires/points lebih dari 0", func(t *testing.T) {
		c := newConcept(t)
		for _, p := range []int32{0, -1} {
			if _, err := c.Claim(ctx, userA, p); !errors.Is(err, ErrInvalidPoints) {
				t.Fatalf("points=%d err=%v", p, err)
			}
		}
	})
}

func TestSpend(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/saldo berkurang", func(t *testing.T) {
		c := newConcept(t)
		_, _ = c.Claim(ctx, userA, 100)
		b, err := c.Spend(ctx, userA, 40)
		if err != nil || b.Points != 60 {
			t.Fatalf("b=%+v err=%v", b, err)
		}
	})
	t.Run("effects/boleh menghabiskan seluruh saldo", func(t *testing.T) {
		c := newConcept(t)
		_, _ = c.Claim(ctx, userA, 100)
		b, err := c.Spend(ctx, userA, 100)
		if err != nil || b.Points != 0 {
			t.Fatalf("b=%+v err=%v", b, err)
		}
	})
	t.Run("requires/points lebih dari 0", func(t *testing.T) {
		c := newConcept(t)
		_, _ = c.Claim(ctx, userA, 100)
		for _, p := range []int32{0, -1} {
			if _, err := c.Spend(ctx, userA, p); !errors.Is(err, ErrInvalidPoints) {
				t.Fatalf("points=%d err=%v", p, err)
			}
		}
	})
	t.Run("requires/saldo user cukup", func(t *testing.T) {
		c := newConcept(t)
		_, _ = c.Claim(ctx, userA, 30)
		if _, err := c.Spend(ctx, userA, 31); !errors.Is(err, ErrInsufficientPoints) {
			t.Fatalf("err=%v", err)
		}
		got, _ := c.GetBalance(ctx, userA)
		if got.Points != 30 {
			t.Fatalf("saldo tidak boleh berubah saat ditolak: %d", got.Points)
		}
	})
	t.Run("requires/user tanpa saldo dianggap 0 poin", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.Spend(ctx, userB, 1); !errors.Is(err, ErrInsufficientPoints) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestGetBalance(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/mengembalikan saldo user", func(t *testing.T) {
		c := newConcept(t)
		_, _ = c.Claim(ctx, userA, 75)
		b, err := c.GetBalance(ctx, userA)
		if err != nil || b.Points != 75 || b.UserID != userA {
			t.Fatalf("b=%+v err=%v", b, err)
		}
	})
	t.Run("effects/user tanpa baris saldo bernilai 0", func(t *testing.T) {
		c := newConcept(t)
		b, err := c.GetBalance(ctx, userB)
		if err != nil || b.Points != 0 || b.UserID != userB {
			t.Fatalf("b=%+v err=%v", b, err)
		}
	})
}

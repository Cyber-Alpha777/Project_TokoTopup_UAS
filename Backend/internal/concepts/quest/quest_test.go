package quest

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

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
	userA     = int64(900001)
	userB     = int64(900002)
	missingID = int64(999999999)
)

func setClock(c *Concept, at time.Time) { c.now = func() time.Time { return at } }

func mk(t *testing.T, c *Concept, label string, target int32) Quest {
	t.Helper()
	q, err := c.Create(context.Background(), label, 50, target, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func contains(list []Quest, id int64) bool {
	for _, q := range list {
		if q.ID == id {
			return true
		}
	}
	return false
}

func TestCreate(t *testing.T) {
	ctx := context.Background()
	future := time.Now().Add(time.Hour)
	t.Run("effects/quest baru active", func(t *testing.T) {
		c := newConcept(t)
		q, err := c.Create(ctx, "Beli 3x", 100, 3, future)
		if err != nil || !q.Active || q.Label != "Beli 3x" || q.Points != 100 || q.Target != 3 {
			t.Fatalf("q=%+v err=%v", q, err)
		}
	})
	t.Run("requires/points lebih dari 0", func(t *testing.T) {
		c := newConcept(t)
		for _, p := range []int32{0, -1} {
			if _, err := c.Create(ctx, "x", p, 1, future); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("points=%d err=%v", p, err)
			}
		}
	})
	t.Run("requires/target lebih dari 0", func(t *testing.T) {
		c := newConcept(t)
		for _, tg := range []int32{0, -1} {
			if _, err := c.Create(ctx, "x", 10, tg, future); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("target=%d err=%v", tg, err)
			}
		}
	})
	t.Run("requires/expiresAt setelah waktu sekarang", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.Create(ctx, "x", 10, 1, time.Now().Add(-time.Minute)); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/label tidak kosong", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.Create(ctx, "", 10, 1, future); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestAddProgress(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/progress dibuat dan current bertambah", func(t *testing.T) {
		c := newConcept(t)
		q := mk(t, c, "Beli 3x", 3)
		p, err := c.AddProgress(ctx, userA, q.ID, 1)
		if err != nil || p.Current != 1 || p.Completed || p.UserID != userA || p.QuestID != q.ID {
			t.Fatalf("p=%+v err=%v", p, err)
		}
	})
	t.Run("effects/completed true saat current mencapai target", func(t *testing.T) {
		c := newConcept(t)
		q := mk(t, c, "Beli 3x", 3)
		_, _ = c.AddProgress(ctx, userA, q.ID, 1)
		p, err := c.AddProgress(ctx, userA, q.ID, 2)
		if err != nil || p.Current != 3 || !p.Completed {
			t.Fatalf("p=%+v err=%v", p, err)
		}
	})
	t.Run("effects/progress tiap user terpisah", func(t *testing.T) {
		c := newConcept(t)
		q := mk(t, c, "Beli 2x", 2)
		_, _ = c.AddProgress(ctx, userA, q.ID, 1)
		p, err := c.AddProgress(ctx, userB, q.ID, 1)
		if err != nil || p.Current != 1 || p.Completed {
			t.Fatalf("p=%+v err=%v", p, err)
		}
	})
	t.Run("requires/amount lebih dari 0", func(t *testing.T) {
		c := newConcept(t)
		q := mk(t, c, "x", 1)
		for _, a := range []int32{0, -1} {
			if _, err := c.AddProgress(ctx, userA, q.ID, a); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("amount=%d err=%v", a, err)
			}
		}
	})
	t.Run("requires/quest ada", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.AddProgress(ctx, userA, missingID, 1); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/quest active", func(t *testing.T) {
		c := newConcept(t)
		q := mk(t, c, "x", 1)
		_, _ = c.Deactivate(ctx, q.ID)
		if _, err := c.AddProgress(ctx, userA, q.ID, 1); !errors.Is(err, ErrInactive) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/waktu sekarang sebelum expiresAt", func(t *testing.T) {
		c := newConcept(t)
		q := mk(t, c, "x", 1)
		setClock(c, time.Now().Add(2*time.Hour))
		if _, err := c.AddProgress(ctx, userA, q.ID, 1); !errors.Is(err, ErrExpired) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/progress user belum completed", func(t *testing.T) {
		c := newConcept(t)
		q := mk(t, c, "x", 1)
		_, _ = c.AddProgress(ctx, userA, q.ID, 1) // langsung completed
		if _, err := c.AddProgress(ctx, userA, q.ID, 1); !errors.Is(err, ErrAlreadyCompleted) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestDeactivate(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/active jadi false", func(t *testing.T) {
		c := newConcept(t)
		q := mk(t, c, "x", 1)
		got, err := c.Deactivate(ctx, q.ID)
		if err != nil || got.Active {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	})
	t.Run("requires/quest ada", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.Deactivate(ctx, missingID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/quest masih active", func(t *testing.T) {
		c := newConcept(t)
		q := mk(t, c, "x", 1)
		_, _ = c.Deactivate(ctx, q.ID)
		if _, err := c.Deactivate(ctx, q.ID); !errors.Is(err, ErrInactive) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestDelete(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/quest dan semua progress-nya terhapus", func(t *testing.T) {
		c := newConcept(t)
		q := mk(t, c, "x", 3)
		_, _ = c.AddProgress(ctx, userA, q.ID, 1)
		_, _ = c.Deactivate(ctx, q.ID)
		if err := c.Delete(ctx, q.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := c.Get(ctx, q.ID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("quest harus hilang: err=%v", err)
		}
		prog, err := c.ListProgressByUser(ctx, userA)
		if err != nil || len(prog) != 0 {
			t.Fatalf("progress harus ikut terhapus: %+v err=%v", prog, err)
		}
	})
	t.Run("effects/quest kedaluwarsa boleh dihapus walau masih active", func(t *testing.T) {
		c := newConcept(t)
		q := mk(t, c, "x", 1)
		setClock(c, time.Now().Add(2*time.Hour))
		if err := c.Delete(ctx, q.ID); err != nil {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/quest ada", func(t *testing.T) {
		c := newConcept(t)
		if err := c.Delete(ctx, missingID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/kedaluwarsa atau tidak active", func(t *testing.T) {
		c := newConcept(t)
		q := mk(t, c, "x", 1) // active dan belum kedaluwarsa
		if err := c.Delete(ctx, q.ID); !errors.Is(err, ErrNotDeletable) {
			t.Fatalf("err=%v", err)
		}
		if _, err := c.Get(ctx, q.ID); err != nil {
			t.Fatalf("quest harus tetap ada: %v", err)
		}
	})
}

func TestListActive(t *testing.T) {
	ctx := context.Background()
	c := newConcept(t)
	base := time.Now()
	aktif := mk(t, c, "aktif", 1)
	mati := mk(t, c, "mati", 1)
	_, _ = c.Deactivate(ctx, mati.ID)
	// quest kedaluwarsa: dibuat saat jam diputar mundur, lalu jam dikembalikan
	setClock(c, base.Add(-2*time.Hour))
	lewat, err := c.Create(ctx, "lewat", 10, 1, base.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	setClock(c, base)

	list, err := c.ListActive(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !contains(list, aktif.ID) || contains(list, mati.ID) || contains(list, lewat.ID) {
		t.Fatalf("aktif=%v mati=%v lewat=%v", contains(list, aktif.ID), contains(list, mati.ID), contains(list, lewat.ID))
	}
}

func TestListOpenForUser(t *testing.T) {
	ctx := context.Background()
	c := newConcept(t)
	q := mk(t, c, "Beli 1x", 1)
	mati := mk(t, c, "mati", 1)
	_, _ = c.Deactivate(ctx, mati.ID)
	_, _ = c.AddProgress(ctx, userA, q.ID, 1) // userA menyelesaikan q

	forA, err := c.ListOpenForUser(ctx, userA)
	if err != nil {
		t.Fatal(err)
	}
	forB, err := c.ListOpenForUser(ctx, userB)
	if err != nil {
		t.Fatal(err)
	}
	if contains(forA, q.ID) {
		t.Fatal("quest yang sudah completed tidak boleh terbuka untuk userA")
	}
	if !contains(forB, q.ID) {
		t.Fatal("quest harus tetap terbuka untuk userB")
	}
	if contains(forA, mati.ID) || contains(forB, mati.ID) {
		t.Fatal("quest nonaktif tidak boleh terbuka")
	}
}

func TestListAll(t *testing.T) {
	ctx := context.Background()
	c := newConcept(t)
	aktif := mk(t, c, "aktif", 1)
	mati := mk(t, c, "mati", 1)
	_, _ = c.Deactivate(ctx, mati.ID)
	list, err := c.ListAll(ctx)
	if err != nil || !contains(list, aktif.ID) || !contains(list, mati.ID) {
		t.Fatalf("ListAll harus memuat quest aktif dan nonaktif: err=%v", err)
	}
}

func TestListProgressByUser(t *testing.T) {
	ctx := context.Background()
	c := newConcept(t)
	q1 := mk(t, c, "satu", 5)
	q2 := mk(t, c, "dua", 5)
	_, _ = c.AddProgress(ctx, userA, q2.ID, 1)
	_, _ = c.AddProgress(ctx, userA, q1.ID, 2)
	_, _ = c.AddProgress(ctx, userB, q1.ID, 1)
	list, err := c.ListProgressByUser(ctx, userA)
	if err != nil || len(list) != 2 || list[0].QuestID != q1.ID || list[1].QuestID != q2.ID {
		t.Fatalf("list=%+v err=%v", list, err)
	}
}

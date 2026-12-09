package admincatalog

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

const missingID = int64(999999999)

func TestAddGame(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/game baru active", func(t *testing.T) {
		c := newConcept(t)
		g, err := c.AddGame(ctx, "Valorant")
		if err != nil || !g.Active || g.Name != "Valorant" {
			t.Fatalf("g=%+v err=%v", g, err)
		}
	})
	t.Run("requires/nama belum dipakai", func(t *testing.T) {
		c := newConcept(t)
		_, _ = c.AddGame(ctx, "Valorant")
		if _, err := c.AddGame(ctx, "Valorant"); !errors.Is(err, ErrNameTaken) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestAddProduct(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/produk baru active", func(t *testing.T) {
		c := newConcept(t)
		g, _ := c.AddGame(ctx, "G")
		p, err := c.AddProduct(ctx, g.ID, "10 Diamonds", 1000)
		if err != nil || !p.Active || p.Price != 1000 || p.GameID != g.ID {
			t.Fatalf("p=%+v err=%v", p, err)
		}
	})
	t.Run("requires/price lebih dari 0", func(t *testing.T) {
		c := newConcept(t)
		g, _ := c.AddGame(ctx, "G")
		for _, price := range []int64{0, -5} {
			if _, err := c.AddProduct(ctx, g.ID, "x", price); !errors.Is(err, ErrInvalidPrice) {
				t.Fatalf("price=%d err=%v", price, err)
			}
		}
	})
	t.Run("requires/game ada", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.AddProduct(ctx, missingID, "x", 100); !errors.Is(err, ErrGameNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/game active", func(t *testing.T) {
		c := newConcept(t)
		g, _ := c.AddGame(ctx, "G")
		if _, err := c.q.db.Exec(ctx, "UPDATE games SET active = FALSE WHERE id = $1", g.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := c.AddProduct(ctx, g.ID, "x", 100); !errors.Is(err, ErrGameInactive) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestUpdatePrice(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/harga berubah", func(t *testing.T) {
		c := newConcept(t)
		g, _ := c.AddGame(ctx, "G")
		p, _ := c.AddProduct(ctx, g.ID, "x", 100)
		got, err := c.UpdatePrice(ctx, p.ID, 250)
		if err != nil || got.Price != 250 {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	})
	t.Run("requires/price lebih dari 0", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.UpdatePrice(ctx, 1, 0); !errors.Is(err, ErrInvalidPrice) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/product ada", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.UpdatePrice(ctx, missingID, 100); !errors.Is(err, ErrProductNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestDeactivate(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/active jadi false", func(t *testing.T) {
		c := newConcept(t)
		g, _ := c.AddGame(ctx, "G")
		p, _ := c.AddProduct(ctx, g.ID, "x", 100)
		got, err := c.Deactivate(ctx, p.ID)
		if err != nil || got.Active {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	})
	t.Run("requires/product ada", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.Deactivate(ctx, missingID); !errors.Is(err, ErrProductNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("requires/product masih active", func(t *testing.T) {
		c := newConcept(t)
		g, _ := c.AddGame(ctx, "G")
		p, _ := c.AddProduct(ctx, g.ID, "x", 100)
		_, _ = c.Deactivate(ctx, p.ID)
		if _, err := c.Deactivate(ctx, p.ID); !errors.Is(err, ErrAlreadyInactive) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestListProducts(t *testing.T) {
	ctx := context.Background()
	t.Run("effects/hanya active, urut harga", func(t *testing.T) {
		c := newConcept(t)
		g, _ := c.AddGame(ctx, "G")
		_, _ = c.AddProduct(ctx, g.ID, "mahal", 900)
		murah, _ := c.AddProduct(ctx, g.ID, "murah", 100)
		mati, _ := c.AddProduct(ctx, g.ID, "mati", 500)
		_, _ = c.Deactivate(ctx, mati.ID)
		list, err := c.ListProducts(ctx, g.ID)
		if err != nil || len(list) != 2 || list[0].ID != murah.ID {
			t.Fatalf("list=%+v err=%v", list, err)
		}
	})
	t.Run("requires/game ada", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.ListProducts(ctx, missingID); !errors.Is(err, ErrGameNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestListGames(t *testing.T) {
	ctx := context.Background()
	c := newConcept(t)
	aktif, _ := c.AddGame(ctx, "Aktif")
	mati, _ := c.AddGame(ctx, "Mati")
	_, _ = c.q.db.Exec(ctx, "UPDATE games SET active = FALSE WHERE id = $1", mati.ID)
	list, err := c.ListGames(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var sawAktif, sawMati bool
	for _, g := range list {
		sawAktif = sawAktif || g.ID == aktif.ID
		sawMati = sawMati || g.ID == mati.ID
	}
	if !sawAktif || sawMati {
		t.Fatalf("sawAktif=%v sawMati=%v", sawAktif, sawMati)
	}
}

func TestUpdateProduct(t *testing.T) {
	ctx := context.Background()

	t.Run("berhasil mengubah detail produk", func(t *testing.T) {
		c := newConcept(t)
		g, err := c.AddGame(ctx, "Game Update Product")
		if err != nil {
			t.Fatal(err)
		}
		p, err := c.AddProduct(ctx, g.ID, "Produk Lama", 100)
		if err != nil {
			t.Fatal(err)
		}

		got, err := c.UpdateProduct(ctx, p.ID, ProductEdit{
			Label: "  Produk Baru  ", Category: "  Voucher  ",
			Price: 200, OldPrice: 300,
		})
		if err != nil {
			t.Fatal(err)
		}
		if got.Label != "Produk Baru" || got.Category != "Voucher" ||
			got.Price != 200 || got.OldPrice != 300 {
			t.Fatalf("hasil update tidak sesuai: %+v", got)
		}
	})

	t.Run("harga tidak valid", func(t *testing.T) {
		c := newConcept(t)
		for _, price := range []int64{0, -1} {
			_, err := c.UpdateProduct(ctx, 1, ProductEdit{
				Label: "Produk", Category: "Top Up", Price: price,
			})
			if !errors.Is(err, ErrInvalidPrice) {
				t.Fatalf("price=%d, err=%v", price, err)
			}
		}
	})

	t.Run("detail tidak valid", func(t *testing.T) {
		c := newConcept(t)
		cases := []ProductEdit{
			{Label: "", Category: "Top Up", Price: 100},
			{Label: "Produk", Category: "", Price: 100},
			{Label: "Produk", Category: "Top Up", Price: 100, OldPrice: 100},
			{Label: "Produk", Category: "Top Up", Price: 100, OldPrice: 50},
		}
		for _, edit := range cases {
			_, err := c.UpdateProduct(ctx, 1, edit)
			if !errors.Is(err, ErrInvalidDetails) {
				t.Fatalf("edit=%+v, err=%v", edit, err)
			}
		}
	})

	t.Run("produk tidak ditemukan", func(t *testing.T) {
		c := newConcept(t)
		_, err := c.UpdateProduct(ctx, missingID, ProductEdit{
			Label: "Produk", Category: "Top Up", Price: 100,
		})
		if !errors.Is(err, ErrProductNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestActivateProduct(t *testing.T) {
	ctx := context.Background()

	t.Run("berhasil mengaktifkan produk", func(t *testing.T) {
		c := newConcept(t)
		g, err := c.AddGame(ctx, "Game Activate Product")
		if err != nil {
			t.Fatal(err)
		}
		p, err := c.AddProduct(ctx, g.ID, "Produk", 100)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Deactivate(ctx, p.ID); err != nil {
			t.Fatal(err)
		}

		got, err := c.Activate(ctx, p.ID)
		if err != nil || !got.Active {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	})

	t.Run("produk sudah aktif", func(t *testing.T) {
		c := newConcept(t)
		g, err := c.AddGame(ctx, "Game Already Active Product")
		if err != nil {
			t.Fatal(err)
		}
		p, err := c.AddProduct(ctx, g.ID, "Produk", 100)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Activate(ctx, p.ID); !errors.Is(err, ErrAlreadyActive) {
			t.Fatalf("err=%v", err)
		}
	})

	t.Run("produk tidak ditemukan", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.Activate(ctx, missingID); !errors.Is(err, ErrProductNotFound) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestGameActivation(t *testing.T) {
	ctx := context.Background()

	t.Run("game tidak ditemukan", func(t *testing.T) {
		c := newConcept(t)
		if _, err := c.GetGame(ctx, missingID); !errors.Is(err, ErrGameNotFound) {
			t.Fatalf("GetGame err=%v", err)
		}
		if _, err := c.DeactivateGame(ctx, missingID); !errors.Is(err, ErrGameNotFound) {
			t.Fatalf("DeactivateGame err=%v", err)
		}
		if _, err := c.ActivateGame(ctx, missingID); !errors.Is(err, ErrGameNotFound) {
			t.Fatalf("ActivateGame err=%v", err)
		}
	})

	t.Run("nonaktifkan dan aktifkan kembali game", func(t *testing.T) {
		c := newConcept(t)
		g, err := c.AddGame(ctx, "Game Toggle Status")
		if err != nil {
			t.Fatal(err)
		}

		got, err := c.DeactivateGame(ctx, g.ID)
		if err != nil || got.Active {
			t.Fatalf("hasil deactivate: got=%+v err=%v", got, err)
		}

		if _, err := c.DeactivateGame(ctx, g.ID); !errors.Is(err, ErrAlreadyInactive) {
			t.Fatalf("game nonaktif: err=%v", err)
		}

		got, err = c.ActivateGame(ctx, g.ID)
		if err != nil || !got.Active {
			t.Fatalf("hasil activate: got=%+v err=%v", got, err)
		}

		if _, err := c.ActivateGame(ctx, g.ID); !errors.Is(err, ErrAlreadyActive) {
			t.Fatalf("game sudah aktif: err=%v", err)
		}
	})
}

func TestAdminReadMethods(t *testing.T) {
	ctx := context.Background()
	c := newConcept(t)

	g1, err := c.AddGame(ctx, "Admin Read Game One")
	if err != nil {
		t.Fatal(err)
	}
	g2, err := c.AddGame(ctx, "Admin Read Game Two")
	if err != nil {
		t.Fatal(err)
	}

	p1, err := c.AddProduct(ctx, g1.ID, "Produk Aktif", 100)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := c.AddProduct(ctx, g1.ID, "Produk Akan Nonaktif", 200)
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.AddProduct(ctx, g2.ID, "Produk Game Kedua", 300)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Deactivate(ctx, p2.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DeactivateGame(ctx, g2.ID); err != nil {
		t.Fatal(err)
	}

	t.Run("ListAllGames menyertakan game nonaktif", func(t *testing.T) {
		list, err := c.ListAllGames(ctx)
		if err != nil {
			t.Fatal(err)
		}
		foundInactive := false
		for _, g := range list {
			if g.ID == g2.ID {
				foundInactive = true
			}
		}
		if !foundInactive {
			t.Fatal("game nonaktif tidak ditemukan dalam daftar admin")
		}
	})

	t.Run("ListProductsAdmin semua produk", func(t *testing.T) {
		list, err := c.ListProductsAdmin(ctx, 0)
		if err != nil {
			t.Fatal(err)
		}
		foundActive, foundInactive := false, false
		for _, p := range list {
			if p.ID == p1.ID {
				foundActive = true
			}
			if p.ID == p2.ID && !p.Active {
				foundInactive = true
			}
		}
		if !foundActive || !foundInactive {
			t.Fatalf("produk aktif ditemukan=%v, produk nonaktif ditemukan=%v", foundActive, foundInactive)
		}
	})

	t.Run("ListProductsAdmin berdasarkan game", func(t *testing.T) {
		list, err := c.ListProductsAdmin(ctx, g1.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range list {
			if p.GameID != g1.ID {
				t.Fatalf("produk dari game lain ditemukan: %+v", p)
			}
		}
	})

	t.Run("GetProduct berhasil dan tidak ditemukan", func(t *testing.T) {
		got, err := c.GetProduct(ctx, p1.ID)
		if err != nil || got.ID != p1.ID {
			t.Fatalf("got=%+v err=%v", got, err)
		}
		if _, err := c.GetProduct(ctx, missingID); !errors.Is(err, ErrProductNotFound) {
			t.Fatalf("err=%v", err)
		}
	})

	t.Run("Catalog hanya berisi game dan produk aktif", func(t *testing.T) {
		list, err := c.Catalog(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range list {
			if !item.Game.Active {
				t.Fatalf("game nonaktif masuk katalog: %+v", item.Game)
			}
			if len(item.Products) == 0 {
				t.Fatalf("game tanpa produk masuk katalog: %+v", item.Game)
			}
			for _, p := range item.Products {
				if !p.Active {
					t.Fatalf("produk nonaktif masuk katalog: %+v", p)
				}
			}
		}
	})
}

func TestBulkByIDs(t *testing.T) {
	ctx := context.Background()
	c := newConcept(t)

	g, err := c.AddGame(ctx, "Bulk Lookup Game")
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.AddProduct(ctx, g.ID, "Bulk Lookup Product", 100)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("ID kosong menghasilkan map kosong", func(t *testing.T) {
		products, err := c.ProductsByIDs(ctx, nil)
		if err != nil || len(products) != 0 {
			t.Fatalf("products=%v err=%v", products, err)
		}
		games, err := c.GamesByIDs(ctx, []int64{})
		if err != nil || len(games) != 0 {
			t.Fatalf("games=%v err=%v", games, err)
		}
	})

	t.Run("mengambil produk dan game berdasarkan ID", func(t *testing.T) {
		products, err := c.ProductsByIDs(ctx, []int64{p.ID, missingID})
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := products[p.ID]; !ok || got.Label != p.Label {
			t.Fatalf("produk tidak sesuai: %+v", products)
		}

		games, err := c.GamesByIDs(ctx, []int64{g.ID, missingID})
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := games[g.ID]; !ok || got.Name != g.Name {
			t.Fatalf("game tidak sesuai: %+v", games)
		}
	})
}
//
func TestAddGameAndProductDetails(t *testing.T) {
	ctx := context.Background()

	t.Run("platform game tidak valid", func(t *testing.T) {
		c := newConcept(t)
		_, err := c.AddGame(ctx, "Invalid Platform Game", GameDetails{
			Platform: "Console",
		})
		if !errors.Is(err, ErrInvalidDetails) {
			t.Fatalf("err=%v", err)
		}
	})

	t.Run("detail game dan nilai default", func(t *testing.T) {
		c := newConcept(t)
		g, err := c.AddGame(ctx, "Game With Details", GameDetails{
			Publisher: "Publisher Test",
			Platform:  "PC",
			ImageURL:  "https://example.com/game.png",
			IDLabel:   "User ID",
			ZoneLabel: "Zone",
			Popular:   true,
		})
		if err != nil {
			t.Fatal(err)
		}
		if g.Platform != "PC" || g.IDLabel != "User ID" ||
			g.Publisher != "Publisher Test" || !g.Popular {
			t.Fatalf("detail game tidak sesuai: %+v", g)
		}

		defaults, err := c.AddGame(ctx, "Game With Defaults")
		if err != nil {
			t.Fatal(err)
		}
		if defaults.Platform != "Mobile" || defaults.IDLabel != "ID Pemain" {
			t.Fatalf("default game tidak sesuai: %+v", defaults)
		}
	})

	t.Run("harga coret produk tidak valid", func(t *testing.T) {
		c := newConcept(t)
		g, err := c.AddGame(ctx, "Game Product Details")
		if err != nil {
			t.Fatal(err)
		}
		_, err = c.AddProduct(ctx, g.ID, "Produk", 100, ProductDetails{
			Category: "Voucher", OldPrice: 100,
		})
		if !errors.Is(err, ErrInvalidDetails) {
			t.Fatalf("err=%v", err)
		}

		p, err := c.AddProduct(ctx, g.ID, "Produk Valid", 100, ProductDetails{
			Category: "Voucher", OldPrice: 150,
		})
		if err != nil {
			t.Fatal(err)
		}
		if p.Category != "Voucher" || p.OldPrice != 150 {
			t.Fatalf("detail produk tidak sesuai: %+v", p)
		}
	})
}

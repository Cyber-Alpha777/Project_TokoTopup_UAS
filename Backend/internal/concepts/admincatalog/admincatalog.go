package admincatalog

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrNameTaken       = errors.New("admincatalog: nama game sudah dipakai")
	ErrGameNotFound    = errors.New("admincatalog: game tidak ditemukan")
	ErrGameInactive    = errors.New("admincatalog: game tidak aktif")
	ErrProductNotFound = errors.New("admincatalog: produk tidak ditemukan")
	ErrAlreadyInactive = errors.New("admincatalog: game atau produk sudah nonaktif")
	ErrAlreadyActive   = errors.New("admincatalog: game atau produk sudah aktif")
	ErrInvalidPrice    = errors.New("admincatalog: harga harus lebih dari 0")
	ErrInvalidDetails  = errors.New("admincatalog: platform, label, kategori, atau harga coret tidak valid")
)

var platforms = []string{"Mobile", "PC", "Mobile / PC"}

// GameDetails: data tampilan game. Semua boleh kosong; default Platform "Mobile", IDLabel "ID Pemain".
type GameDetails struct {
	Publisher, Platform, ImageURL, IDLabel, ZoneLabel string
	Popular                                           bool
}

// ProductDetails: data tampilan produk. Default Category "Top Up"; OldPrice 0 = tanpa harga coret.
type ProductDetails struct {
	Category string
	OldPrice int64
}

// ProductEdit: seluruh data yang boleh diubah admin lewat updateProduct
// (status aktif diubah lewat activate/deactivate).
type ProductEdit struct {
	Label, Category string
	Price, OldPrice int64
}

// CatalogGame: game aktif beserta produk aktifnya (untuk halaman katalog).
type CatalogGame struct {
	Game
	Products []Product `json:"products"`
}

type Concept struct{ q *Queries }

func NewConcept(db DBTX) *Concept { return &Concept{q: New(db)} }

// addGame — requires: nama belum dipakai game lain
// details opsional (hanya elemen pertama dipakai) supaya pemanggil lama tetap berjalan.
func (c *Concept) AddGame(ctx context.Context, name string, details ...GameDetails) (Game, error) {
	var d GameDetails
	if len(details) > 0 {
		d = details[0]
	}
	if d.Platform == "" {
		d.Platform = "Mobile"
	}
	if d.IDLabel == "" {
		d.IDLabel = "ID Pemain"
	}
	if !slices.Contains(platforms, d.Platform) {
		return Game{}, ErrInvalidDetails
	}
	if _, err := c.q.GetGameByName(ctx, name); err == nil {
		return Game{}, ErrNameTaken
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return Game{}, err
	}
	game, err := c.q.CreateGame(ctx, CreateGameParams{
		Name: name, Publisher: d.Publisher, Platform: d.Platform, ImageUrl: d.ImageURL,
		IDLabel: d.IDLabel, ZoneLabel: d.ZoneLabel, Popular: d.Popular,
	})
	if isUniqueViolation(err) {
		return Game{}, ErrNameTaken
	}
	return game, err
}

// addProduct — requires: game ada dan active; price > 0
func (c *Concept) AddProduct(ctx context.Context, gameID int64, label string, price int64, details ...ProductDetails) (Product, error) {
	d := ProductDetails{}
	if len(details) > 0 {
		d = details[0]
	}
	if d.Category == "" {
		d.Category = "Top Up"
	}
	if price <= 0 {
		return Product{}, ErrInvalidPrice
	}
	if d.OldPrice != 0 && d.OldPrice <= price {
		return Product{}, ErrInvalidDetails
	}
	game, err := c.q.GetGame(ctx, gameID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrGameNotFound
	}
	if err != nil {
		return Product{}, err
	}
	if !game.Active {
		return Product{}, ErrGameInactive
	}
	return c.q.CreateProduct(ctx, CreateProductParams{
		GameID: gameID, Label: label, Price: price, Category: d.Category, OldPrice: d.OldPrice,
	})
}

// updatePrice — requires: product ada; price > 0
func (c *Concept) UpdatePrice(ctx context.Context, productID, price int64) (Product, error) {
	if price <= 0 {
		return Product{}, ErrInvalidPrice
	}
	p, err := c.q.UpdateProductPrice(ctx, UpdateProductPriceParams{ID: productID, Price: price})
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrProductNotFound
	}
	return p, err
}

// updateProduct — requires: product ada; price > 0; label dan category tidak kosong;
// oldPrice = 0 atau > price. Status aktif TIDAK diubah di sini (lihat activate/deactivate).
func (c *Concept) UpdateProduct(ctx context.Context, productID int64, e ProductEdit) (Product, error) {
	if e.Price <= 0 {
		return Product{}, ErrInvalidPrice
	}
	e.Label, e.Category = strings.TrimSpace(e.Label), strings.TrimSpace(e.Category)
	if e.Label == "" || e.Category == "" || (e.OldPrice != 0 && e.OldPrice <= e.Price) {
		return Product{}, ErrInvalidDetails
	}
	p, err := c.q.UpdateProductDetails(ctx, UpdateProductDetailsParams{
		ID: productID, Label: e.Label, Category: e.Category, Price: e.Price, OldPrice: e.OldPrice,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrProductNotFound
	}
	return p, err
}

// deactivate — requires: product ada dan active
func (c *Concept) Deactivate(ctx context.Context, productID int64) (Product, error) {
	p, err := c.q.GetProduct(ctx, productID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrProductNotFound
	}
	if err != nil {
		return Product{}, err
	}
	if !p.Active {
		return Product{}, ErrAlreadyInactive
	}
	return c.q.DeactivateProduct(ctx, productID)
}

// activate — requires: product ada dan tidak active
func (c *Concept) Activate(ctx context.Context, productID int64) (Product, error) {
	p, err := c.q.GetProduct(ctx, productID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrProductNotFound
	}
	if err != nil {
		return Product{}, err
	}
	if p.Active {
		return Product{}, ErrAlreadyActive
	}
	return c.q.ActivateProduct(ctx, productID)
}

// deactivateGame — requires: game ada dan active. Produknya tidak berubah, tetapi
// order baru untuk produk game ini ditolak oleh sync RejectOrderWithInvalidProduct.
func (c *Concept) DeactivateGame(ctx context.Context, gameID int64) (Game, error) {
	g, err := c.GetGame(ctx, gameID)
	if err != nil {
		return Game{}, err
	}
	if !g.Active {
		return Game{}, ErrAlreadyInactive
	}
	return c.q.DeactivateGame(ctx, gameID)
}

// activateGame — requires: game ada dan tidak active
func (c *Concept) ActivateGame(ctx context.Context, gameID int64) (Game, error) {
	g, err := c.GetGame(ctx, gameID)
	if err != nil {
		return Game{}, err
	}
	if g.Active {
		return Game{}, ErrAlreadyActive
	}
	return c.q.ActivateGame(ctx, gameID)
}

// ---- Pembacaan (bukan action pada spec) ----

func (c *Concept) GetGame(ctx context.Context, id int64) (Game, error) {
	g, err := c.q.GetGame(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Game{}, ErrGameNotFound
	}
	return g, err
}

func (c *Concept) ListGames(ctx context.Context) ([]Game, error) {
	return c.q.ListActiveGames(ctx)
}

// ListAllGames: untuk admin, termasuk game nonaktif.
func (c *Concept) ListAllGames(ctx context.Context) ([]Game, error) {
	return c.q.ListAllGames(ctx)
}

func (c *Concept) ListProducts(ctx context.Context, gameID int64) ([]Product, error) {
	game, err := c.q.GetGame(ctx, gameID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !game.Active) {
		return nil, ErrGameNotFound
	}
	if err != nil {
		return nil, err
	}
	return c.q.ListActiveProductsByGame(ctx, gameID)
}

// ListProductsAdmin: untuk admin, termasuk produk nonaktif. gameID 0 = semua game.
func (c *Concept) ListProductsAdmin(ctx context.Context, gameID int64) ([]Product, error) {
	return c.q.ListProductsAdmin(ctx, pgtype.Int8{Int64: gameID, Valid: gameID > 0})
}

// Catalog: game aktif yang punya produk aktif, beserta produknya (satu panggilan untuk halaman katalog).
func (c *Concept) Catalog(ctx context.Context) ([]CatalogGame, error) {
	games, err := c.q.ListActiveGames(ctx)
	if err != nil {
		return nil, err
	}
	products, err := c.q.ListActiveProducts(ctx)
	if err != nil {
		return nil, err
	}
	byGame := make(map[int64][]Product, len(games))
	for _, p := range products {
		byGame[p.GameID] = append(byGame[p.GameID], p)
	}
	out := make([]CatalogGame, 0, len(games))
	for _, g := range games {
		if ps := byGame[g.ID]; len(ps) > 0 {
			out = append(out, CatalogGame{Game: g, Products: ps})
		}
	}
	return out, nil
}

func (c *Concept) GetProduct(ctx context.Context, id int64) (Product, error) {
	p, err := c.q.GetProduct(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrProductNotFound
	}
	return p, err
}

// ProductsByIDs dan GamesByIDs dipakai sync untuk melengkapi tampilan order dengan nama game/produk.
func (c *Concept) ProductsByIDs(ctx context.Context, ids []int64) (map[int64]Product, error) {
	out := make(map[int64]Product, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	items, err := c.q.ListProductsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, p := range items {
		out[p.ID] = p
	}
	return out, nil
}

func (c *Concept) GamesByIDs(ctx context.Context, ids []int64) (map[int64]Game, error) {
	out := make(map[int64]Game, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	items, err := c.q.ListGamesByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, g := range items {
		out[g.ID] = g
	}
	return out, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
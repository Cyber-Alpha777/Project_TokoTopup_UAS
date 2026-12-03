package main

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"vouchstore/internal/auth"
	"vouchstore/internal/concepts/admincatalog"
	"vouchstore/internal/concepts/pointexchange"
	"vouchstore/internal/concepts/quest"
	"vouchstore/internal/config"
)

type item struct {
	label, category string
	price, oldPrice int64
}
type game struct {
	name, publisher, image, idLabel, zoneLabel string
	items                                      []item
}

var games = []game{
	{"Mobile Legends: Bang Bang", "Moonton", "/Mole.jpg", "ID Pengguna", "ID Zona", []item{
		{"5 Diamonds", "Diamonds", 1555, 0}, {"11 + 1 Diamonds", "Diamonds", 3714, 0},
		{"17 + 2 Diamonds", "Diamonds", 5908, 0}, {"25 + 3 Diamonds", "Diamonds", 8451, 0},
		{"40 + 4 Diamonds", "Diamonds", 12909, 0}, {"77 + 8 Diamonds", "Diamonds", 24724, 27000},
		{"Weekly Diamond Pass", "Weekly Pass", 28000, 0}, {"Weekly Diamond Pass x2", "Weekly Pass", 55500, 0},
		{"Twilight Pass", "Twilight Pass", 148000, 0},
	}},
	{"Free Fire", "Garena", "/FF.jpg", "Player ID", "", []item{
		{"5 Diamonds", "Diamonds", 1000, 0}, {"12 Diamonds", "Diamonds", 2000, 0},
		{"50 Diamonds", "Diamonds", 7500, 0}, {"70 Diamonds", "Diamonds", 10000, 0},
		{"140 Diamonds", "Diamonds", 20000, 0}, {"355 Diamonds", "Diamonds", 50000, 56000},
		{"Membership Mingguan", "Membership", 29000, 0}, {"Membership Bulanan", "Membership", 79000, 0},
	}},
	{"FC Mobile", "EA Sports", "/Fc.jpg", "UID", "", []item{
		{"100 FC Points", "FC Points", 15000, 0}, {"520 FC Points", "FC Points", 75000, 0},
		{"1070 FC Points", "FC Points", 150000, 0}, {"2200 FC Points", "FC Points", 300000, 0},
	}},
}

// Poin hanya didapat dari quest (concept QuestReward), lalu ditukar lewat penawaran.
var quests = []struct {
	label          string
	points, target int32
}{
	{"Selesaikan 1 pesanan", 100, 1},
	{"Selesaikan 3 pesanan", 250, 3},
	{"Selesaikan 10 pesanan", 1000, 10},
}

var offers = []pointexchange.OfferSpec{
	{Label: "Diskon 5%", Percent: 5, MaxDiscount: 3000, MinAmount: 5000, Cost: 100, Stock: 100},
	{Label: "Diskon 10%", Percent: 10, MaxDiscount: 5000, MinAmount: 10000, Cost: 300, Stock: 100},
	{Label: "Diskon 20%", Percent: 20, MaxDiscount: 10000, MinAmount: 20000, Cost: 500, Stock: 100},
	{Label: "Potongan IDR 5.000", Value: 5000, MinAmount: 20000, Cost: 250, Stock: 50},
}

func main() {
	cfg := config.Load()
	password := os.Getenv("SEED_PASSWORD")
	if len(password) < 8 {
		log.Fatal("SEED_PASSWORD wajib diisi (minimal 8 karakter)")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	seedUsers(ctx, auth.NewService(pool), password)
	seedCatalog(ctx, admincatalog.NewConcept(pool))
	seedQuests(ctx, quest.NewConcept(pool))
	seedOffers(ctx, pointexchange.NewConcept(pool))
	log.Println("seed selesai")
}

func seedUsers(ctx context.Context, a *auth.Service, password string) {
	users := []auth.RegisterInput{
		{Name: "Admin", Email: "admin@vouchstore.local", Whatsapp: "081200000001",
			BirthDate: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), Role: auth.RoleAdmin},
		{Name: "Raka", Email: "raka@gmail.com", Whatsapp: "081200000002",
			BirthDate: time.Date(2004, 5, 17, 0, 0, 0, 0, time.UTC), Role: auth.RoleMember},
	}
	for _, u := range users {
		u.Password = password
		if _, err := a.Register(ctx, u); err != nil && !errors.Is(err, auth.ErrEmailTaken) {
			log.Fatal(err)
		}
	}
}

func seedCatalog(ctx context.Context, c *admincatalog.Concept) {
	existing, err := c.ListAllGames(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if len(existing) > 0 {
		log.Println("katalog sudah terisi, dilewati")
		return
	}
	for _, g := range games {
		created, err := c.AddGame(ctx, g.name, admincatalog.GameDetails{
			Publisher: g.publisher, Platform: "Mobile", ImageURL: g.image,
			IDLabel: g.idLabel, ZoneLabel: g.zoneLabel, Popular: true,
		})
		if err != nil {
			log.Fatal(err)
		}
		for _, it := range g.items {
			if _, err := c.AddProduct(ctx, created.ID, it.label, it.price,
				admincatalog.ProductDetails{Category: it.category, OldPrice: it.oldPrice}); err != nil {
				log.Fatal(err)
			}
		}
	}
}

func seedQuests(ctx context.Context, q *quest.Concept) {
	existing, err := q.ListAll(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if len(existing) > 0 {
		log.Println("quest sudah terisi, dilewati")
		return
	}
	expires := time.Now().AddDate(1, 0, 0)
	for _, x := range quests {
		if _, err := q.Create(ctx, x.label, x.points, x.target, expires); err != nil {
			log.Fatal(err)
		}
	}
}

func seedOffers(ctx context.Context, p *pointexchange.Concept) {
	existing, err := p.ListAllOffers(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if len(existing) > 0 {
		log.Println("penawaran sudah terisi, dilewati")
		return
	}
	for _, o := range offers {
		if _, err := p.CreateOffer(ctx, o); err != nil {
			log.Fatal(err)
		}
	}
}

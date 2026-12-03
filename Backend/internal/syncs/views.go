package syncs

import (
	"context"

	"vouchstore/internal/concepts/order"
)

// OrderView: order beserta nama game dan produk untuk ditampilkan.
// Penggabungan dilakukan di sync karena concept Order tidak boleh mengenal katalog.
type OrderView struct {
	order.Order
	GameID       int64
	GameName     string
	ProductLabel string
}

func enrichOrders(ctx context.Context, d deps, orders []order.Order) ([]OrderView, error) {
	views := make([]OrderView, len(orders))
	if len(orders) == 0 {
		return views, nil
	}
	seenProduct := map[int64]bool{}
	var productIDs []int64
	for _, o := range orders {
		if !seenProduct[o.ProductID] {
			seenProduct[o.ProductID] = true
			productIDs = append(productIDs, o.ProductID)
		}
	}
	products, err := d.catalog.ProductsByIDs(ctx, productIDs)
	if err != nil {
		return nil, err
	}
	seenGame := map[int64]bool{}
	var gameIDs []int64
	for _, p := range products {
		if !seenGame[p.GameID] {
			seenGame[p.GameID] = true
			gameIDs = append(gameIDs, p.GameID)
		}
	}
	games, err := d.catalog.GamesByIDs(ctx, gameIDs)
	if err != nil {
		return nil, err
	}
	for i, o := range orders {
		v := OrderView{Order: o}
		if p, ok := products[o.ProductID]; ok {
			v.GameID, v.ProductLabel = p.GameID, p.Label
			if g, ok := games[p.GameID]; ok {
				v.GameName = g.Name
			}
		}
		views[i] = v
	}
	return views, nil
}

// GetOrderView: seperti GetOrder, dengan cek kepemilikan, plus nama game dan produk.
func (s *Service) GetOrderView(ctx context.Context, actor Actor, id int64) (OrderView, error) {
	d := newDeps(s.pool)
	o, err := d.orders.Get(ctx, id)
	if err != nil {
		return OrderView{}, err
	}
	if !actor.canSee(o) {
		return OrderView{}, ErrNotFound
	}
	views, err := enrichOrders(ctx, d, []order.Order{o})
	if err != nil {
		return OrderView{}, err
	}
	return views[0], nil
}

// ListOrderViews: riwayat order milik satu pembeli.
func (s *Service) ListOrderViews(ctx context.Context, buyerID int64, status string, page, size int32) ([]OrderView, int64, error) {
	d := newDeps(s.pool)
	items, total, err := d.orders.ListByBuyer(ctx, buyerID, status, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	views, err := enrichOrders(ctx, d, items)
	return views, total, err
}

// ListAllOrderViews: semua order (hanya dipanggil dari endpoint admin).
func (s *Service) ListAllOrderViews(ctx context.Context, status string, page, size int32) ([]OrderView, int64, error) {
	d := newDeps(s.pool)
	items, total, err := d.orders.ListAll(ctx, status, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	views, err := enrichOrders(ctx, d, items)
	return views, total, err
}

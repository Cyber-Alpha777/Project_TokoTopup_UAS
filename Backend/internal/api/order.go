package api

import (
	"net/http"
	"regexp"
	"time"

	"vouchstore/internal/concepts/order"
	"vouchstore/internal/syncs"
)

var idRe = regexp.MustCompile(`^[A-Za-z0-9_#.\-]{4,50}$`)

var orderStatuses = map[string]bool{
	order.StatusPending: true, order.StatusSending: true,
	order.StatusCompleted: true, order.StatusCancelled: true,
}

type createOrderRequest struct {
	ProductID int64  `json:"product_id" validate:"required,gt=0"`
	Price     int64  `json:"price" validate:"omitempty,gt=0"` // opsional; jika ada harus sama dengan harga produk, jika kosong dipakai harga dari DB
	InGameID  string `json:"in_game_id" validate:"required,min=4,max=50"`
	ZoneID    string `json:"zone_id" validate:"omitempty,numeric,min=3,max=5"`
}

// game_id, game_name, dan product_label hanya terisi pada respons yang diperkaya (detail dan daftar order).
type orderResponse struct {
	ID           int64     `json:"id"`
	BuyerID      int64     `json:"buyer_id"`
	ProductID    int64     `json:"product_id"`
	GameID       int64     `json:"game_id,omitempty"`
	GameName     string    `json:"game_name,omitempty"`
	ProductLabel string    `json:"product_label,omitempty"`
	InGameID     string    `json:"in_game_id"`
	ZoneID       string    `json:"zone_id,omitempty"`
	Price        int64     `json:"price"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

func toOrderResponse(o order.Order) orderResponse {
	return orderResponse{
		ID: o.ID, BuyerID: o.BuyerID, ProductID: o.ProductID, InGameID: o.InGameID, ZoneID: o.ZoneID.String,
		Price: o.Price, Status: o.Status, CreatedAt: o.CreatedAt.Time,
	}
}

func toOrderViewResponse(v syncs.OrderView) orderResponse {
	res := toOrderResponse(v.Order)
	res.GameID, res.GameName, res.ProductLabel = v.GameID, v.GameName, v.ProductLabel
	return res
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	u, _ := UserFrom(r.Context())
	var req createOrderRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	fields := validateStruct(req)
	if req.InGameID != "" && !idRe.MatchString(req.InGameID) {
		fields["in_game_id"] = "ID pemain tidak valid"
	}
	if len(fields) > 0 {
		writeValidation(w, fields)
		return
	}
	o, err := h.sync.PlaceOrder(r.Context(), syncs.PlaceOrderInput{
		BuyerID: u.ID, ProductID: req.ProductID, Price: req.Price,
		InGameID: req.InGameID, ZoneID: req.ZoneID,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toOrderResponse(o))
}

func (h *Handler) ListOrders(w http.ResponseWriter, r *http.Request) {
	u, _ := UserFrom(r.Context())
	status := r.URL.Query().Get("status")
	if status != "" && !orderStatuses[status] {
		writeError(w, http.StatusBadRequest, "invalid_status", "status tidak valid")
		return
	}
	page := queryInt(r, "page", 1, 1, 1_000_000)
	size := queryInt(r, "page_size", 10, 1, 50)
	items, total, err := h.sync.ListOrderViews(r.Context(), u.ID, status, int32(page), int32(size))
	if err != nil {
		internalError(w, err)
		return
	}
	data := make([]orderResponse, 0, len(items))
	for _, o := range items {
		data = append(data, toOrderViewResponse(o))
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": data, "page": page, "page_size": size, "total": total})
}

// GetOrder: member hanya bisa melihat ordernya sendiri; admin bisa melihat semua
// dan responsnya memuat nama dan email pembeli.
func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	actor := actorFrom(r)
	o, err := h.sync.GetOrderView(r.Context(), actor, id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if actor.IsAdmin {
		users, err := h.auth.UsersByIDs(r.Context(), []int64{o.BuyerID})
		if err != nil {
			internalError(w, err)
			return
		}
		u := users[o.BuyerID]
		writeJSON(w, http.StatusOK, adminOrderResponse{orderResponse: toOrderViewResponse(o), BuyerName: u.Name, BuyerEmail: u.Email})
		return
	}
	writeJSON(w, http.StatusOK, toOrderViewResponse(o))
}

func (h *Handler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	u, _ := UserFrom(r.Context())
	o, err := h.sync.CancelOrder(r.Context(), u.ID, id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toOrderResponse(o))
}

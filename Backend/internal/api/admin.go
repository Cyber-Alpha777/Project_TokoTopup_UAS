package api

import (
	"net/http"
	"regexp"
	"strconv"
	"time"

	"vouchstore/internal/concepts/admincatalog"
	"vouchstore/internal/concepts/pointexchange"
	"vouchstore/internal/concepts/voucher"
)

// Semua handler di file ini dipasang di bawah RequireRole(admin) pada router.

// image_url: path di frontend (/gambar.jpg) atau URL https.
var imageRe = regexp.MustCompile(`^(/[A-Za-z0-9._\-/]+|https://[^\s"'<>]+)$`)

type addGameRequest struct {
	Name      string `json:"name" validate:"required,min=2,max=100"`
	Publisher string `json:"publisher" validate:"omitempty,max=100"`
	Platform  string `json:"platform" validate:"omitempty,max=20"` // Mobile | PC | Mobile / PC, diperiksa concept
	ImageURL  string `json:"image_url" validate:"omitempty,max=255"`
	IDLabel   string `json:"id_label" validate:"omitempty,max=30"`
	ZoneLabel string `json:"zone_label" validate:"omitempty,max=30"`
	Popular   bool   `json:"popular"`
}

type addProductRequest struct {
	Label    string `json:"label" validate:"required,max=100"`
	Price    int64  `json:"price" validate:"required,gt=0"`
	Category string `json:"category" validate:"omitempty,max=50"`
	OldPrice int64  `json:"old_price" validate:"omitempty,gt=0"`
}

type updatePriceRequest struct {
	Price int64 `json:"price" validate:"required,gt=0"`
}

type updateProductRequest struct {
	Label    string `json:"label" validate:"required,max=100"`
	Category string `json:"category" validate:"required,max=50"`
	Price    int64  `json:"price" validate:"required,gt=0"`
	OldPrice int64  `json:"old_price" validate:"omitempty,gt=0"`
}

// Voucher: isi discount (nominal) ATAU percent + max_discount (persen). Kombinasi salah ditolak concept.
type createVoucherRequest struct {
	Code        string    `json:"code" validate:"required,min=3,max=30"`
	Discount    int64     `json:"discount" validate:"omitempty,gt=0"`
	Percent     int32     `json:"percent" validate:"omitempty,gte=1,lte=100"`
	MaxDiscount int64     `json:"max_discount" validate:"omitempty,gt=0"`
	MinAmount   int64     `json:"min_amount" validate:"omitempty,gte=0"`
	Quota       int32     `json:"quota" validate:"required,gt=0"`
	ExpiresAt   time.Time `json:"expires_at" validate:"required"`
	OwnerID     *int64    `json:"owner_id" validate:"omitempty,gt=0"`
}

type createQuestRequest struct {
	Label     string    `json:"label" validate:"required,max=100"`
	Points    int32     `json:"points" validate:"required,gt=0"`
	Target    int32     `json:"target" validate:"required,gt=0"`
	ExpiresAt time.Time `json:"expires_at" validate:"required"`
}

type createOfferRequest struct {
	Label       string `json:"label" validate:"required,max=100"`
	Value       int64  `json:"value" validate:"omitempty,gt=0"`
	Percent     int32  `json:"percent" validate:"omitempty,gte=1,lte=100"`
	MaxDiscount int64  `json:"max_discount" validate:"omitempty,gt=0"`
	MinAmount   int64  `json:"min_amount" validate:"omitempty,gte=0"`
	Cost        int32  `json:"cost" validate:"required,gt=0"`
	Stock       int32  `json:"stock" validate:"required,gt=0"`
}

// bind membaca body JSON lalu memvalidasinya; false berarti respons error sudah ditulis.
func bind(w http.ResponseWriter, r *http.Request, dst any) bool {
	if !decodeJSON(w, r, dst) {
		return false
	}
	if fields := validateStruct(dst); len(fields) > 0 {
		writeValidation(w, fields)
		return false
	}
	return true
}

/* ---------------- order ---------------- */

type adminOrderResponse struct {
	orderResponse
	BuyerName  string `json:"buyer_name"`
	BuyerEmail string `json:"buyer_email"`
}

// AdminListOrders: semua order dengan filter status dan paginasi (halaman Kelola Pesanan).
func (h *Handler) AdminListOrders(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status != "" && !orderStatuses[status] {
		writeError(w, http.StatusBadRequest, "invalid_status", "status tidak valid")
		return
	}
	page := queryInt(r, "page", 1, 1, 1_000_000)
	size := queryInt(r, "page_size", 10, 1, 50)
	items, total, err := h.sync.ListAllOrderViews(r.Context(), status, int32(page), int32(size))
	if err != nil {
		internalError(w, err)
		return
	}
	seen := map[int64]bool{}
	var buyerIDs []int64
	for _, o := range items {
		if !seen[o.BuyerID] {
			seen[o.BuyerID] = true
			buyerIDs = append(buyerIDs, o.BuyerID)
		}
	}
	users, err := h.auth.UsersByIDs(r.Context(), buyerIDs)
	if err != nil {
		internalError(w, err)
		return
	}
	data := make([]adminOrderResponse, 0, len(items))
	for _, o := range items {
		u := users[o.BuyerID]
		data = append(data, adminOrderResponse{orderResponse: toOrderViewResponse(o), BuyerName: u.Name, BuyerEmail: u.Email})
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": data, "page": page, "page_size": size, "total": total})
}

// CompleteOrder: Order.markCompleted + sync CompletedOrderAdvancesQuests + CompletedQuestGrantsReward.
func (h *Handler) CompleteOrder(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	o, err := h.sync.CompleteOrder(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toOrderResponse(o))
}

/* ---------------- game ---------------- */

func (h *Handler) ListAllGames(w http.ResponseWriter, r *http.Request) {
	games, err := h.catalog.ListAllGames(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, games)
}

func (h *Handler) AddGame(w http.ResponseWriter, r *http.Request) {
	var req addGameRequest
	if !bind(w, r, &req) {
		return
	}
	if req.ImageURL != "" && !imageRe.MatchString(req.ImageURL) {
		writeValidation(w, map[string]string{"image_url": "harus berupa path (/gambar.jpg) atau URL https"})
		return
	}
	g, err := h.catalog.AddGame(r.Context(), req.Name, admincatalog.GameDetails{
		Publisher: req.Publisher, Platform: req.Platform, ImageURL: req.ImageURL,
		IDLabel: req.IDLabel, ZoneLabel: req.ZoneLabel, Popular: req.Popular,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (h *Handler) ActivateGame(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	g, err := h.catalog.ActivateGame(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (h *Handler) DeactivateGame(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	g, err := h.catalog.DeactivateGame(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

/* ---------------- produk ---------------- */

// ListProductsAdmin: semua produk termasuk nonaktif; ?game_id= untuk menyaring satu game.
func (h *Handler) ListProductsAdmin(w http.ResponseWriter, r *http.Request) {
	var gameID int64
	if v := r.URL.Query().Get("game_id"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n <= 0 {
			writeError(w, http.StatusBadRequest, "invalid_id", "game_id tidak valid")
			return
		}
		gameID = n
	}
	items, err := h.catalog.ListProductsAdmin(r.Context(), gameID)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) AddProduct(w http.ResponseWriter, r *http.Request) {
	gameID, ok := pathID(w, r)
	if !ok {
		return
	}
	var req addProductRequest
	if !bind(w, r, &req) {
		return
	}
	p, err := h.catalog.AddProduct(r.Context(), gameID, req.Label, req.Price,
		admincatalog.ProductDetails{Category: req.Category, OldPrice: req.OldPrice})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (h *Handler) UpdatePrice(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req updatePriceRequest
	if !bind(w, r, &req) {
		return
	}
	p, err := h.catalog.UpdatePrice(r.Context(), id, req.Price)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// UpdateProduct: edit lengkap (label, kategori, harga, harga coret). Status aktif lewat activate/deactivate.
func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req updateProductRequest
	if !bind(w, r, &req) {
		return
	}
	p, err := h.catalog.UpdateProduct(r.Context(), id, admincatalog.ProductEdit{
		Label: req.Label, Category: req.Category, Price: req.Price, OldPrice: req.OldPrice,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *Handler) ActivateProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	p, err := h.catalog.Activate(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// DeactivateProduct: AdminCatalog.deactivate + sync DeactivatedProductCancelsPendingOrders.
func (h *Handler) DeactivateProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	p, err := h.sync.DeactivateProduct(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

/* ---------------- voucher, quest, offer ---------------- */

func (h *Handler) CreateVoucher(w http.ResponseWriter, r *http.Request) {
	var req createVoucherRequest
	if !bind(w, r, &req) {
		return
	}
	v, err := h.sync.CreateVoucher(r.Context(), voucher.Spec{
		Code: req.Code, Discount: req.Discount, Percent: req.Percent, MaxDiscount: req.MaxDiscount,
		MinAmount: req.MinAmount, Quota: req.Quota, ExpiresAt: req.ExpiresAt, Owner: req.OwnerID,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toVoucherResponse(v))
}

func (h *Handler) ListVouchers(w http.ResponseWriter, r *http.Request) {
	page := queryInt(r, "page", 1, 1, 1_000_000)
	size := queryInt(r, "page_size", 10, 1, 50)
	items, total, err := h.sync.ListVouchers(r.Context(), int32(page), int32(size))
	if err != nil {
		internalError(w, err)
		return
	}
	data := make([]voucherResponse, 0, len(items))
	for _, v := range items {
		data = append(data, toVoucherResponse(v))
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": data, "page": page, "page_size": size, "total": total})
}

func (h *Handler) AdminListQuests(w http.ResponseWriter, r *http.Request) {
	items, err := h.sync.ListAllQuests(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	data := make([]questResponse, 0, len(items))
	for _, q := range items {
		data = append(data, toQuestResponse(q))
	}
	writeJSON(w, http.StatusOK, data)
}

func (h *Handler) CreateQuest(w http.ResponseWriter, r *http.Request) {
	var req createQuestRequest
	if !bind(w, r, &req) {
		return
	}
	q, err := h.sync.CreateQuest(r.Context(), req.Label, req.Points, req.Target, req.ExpiresAt)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toQuestResponse(q))
}

func (h *Handler) DeactivateQuest(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	q, err := h.sync.DeactivateQuest(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toQuestResponse(q))
}

func (h *Handler) DeleteQuest(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.sync.DeleteQuest(r.Context(), id); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) AdminListOffers(w http.ResponseWriter, r *http.Request) {
	items, err := h.sync.ListAllOffers(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) CreateOffer(w http.ResponseWriter, r *http.Request) {
	var req createOfferRequest
	if !bind(w, r, &req) {
		return
	}
	o, err := h.sync.CreateOffer(r.Context(), pointexchange.OfferSpec{
		Label: req.Label, Value: req.Value, Percent: req.Percent, MaxDiscount: req.MaxDiscount,
		MinAmount: req.MinAmount, Cost: req.Cost, Stock: req.Stock,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, o)
}

func (h *Handler) DeactivateOffer(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	o, err := h.sync.DeactivateOffer(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

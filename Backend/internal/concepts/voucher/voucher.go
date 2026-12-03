package voucher

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrInvalidInput    = errors.New("voucher: kode, aturan potongan, kuota, atau masa berlaku tidak valid")
	ErrCodeTaken       = errors.New("voucher: kode sudah dipakai")
	ErrNotFound        = errors.New("voucher: voucher tidak ditemukan")
	ErrInactive        = errors.New("voucher: voucher tidak aktif")
	ErrExpired         = errors.New("voucher: voucher sudah kedaluwarsa")
	ErrQuotaExhausted  = errors.New("voucher: kuota voucher habis")
	ErrNotOwner        = errors.New("voucher: voucher ini milik user lain")
	ErrAlreadyRedeemed = errors.New("voucher: voucher sudah pernah dipakai user ini")
	ErrNoRedemption    = errors.New("voucher: tidak ada pemakaian voucher untuk order ini")
	ErrBelowMinimum    = errors.New("voucher: nilai pembelian belum memenuhi minimal voucher")
)

// Spec adalah aturan sebuah voucher. Pilih SATU jenis potongan:
//   - nominal: Discount > 0, Percent = 0, MaxDiscount = 0
//   - persen : Percent 1-100, MaxDiscount > 0 (batas potongan), Discount = 0
//
// MinAmount = minimal nilai pembelian (0 = tanpa minimal). Owner nil = voucher umum.
type Spec struct {
	Code        string
	Discount    int64
	Percent     int32
	MaxDiscount int64
	MinAmount   int64
	Quota       int32
	ExpiresAt   time.Time
	Owner       *int64
}

// DiscountFor menghitung potongan untuk nilai pembelian amount (dibulatkan ke bawah).
func (v Voucher) DiscountFor(amount int64) int64 {
	if v.Percent > 0 {
		return min(amount*int64(v.Percent)/100, v.MaxDiscount)
	}
	return v.Discount
}

// Concept harus dipanggil di dalam satu transaksi (lihat syncs.tx) agar redeem
// (kuota berkurang + redemption dibuat) dan release bersifat atomik.
type Concept struct {
	q   *Queries
	now func() time.Time // bisa diganti di test
}

func NewConcept(db DBTX) *Concept { return &Concept{q: New(db), now: time.Now} }

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func NormalizeCode(code string) string { return strings.ToUpper(strings.TrimSpace(code)) }

// create — requires: code belum dipakai; aturan potongan sah (lihat Spec); quota > 0;
// minAmount >= 0 (+ expiresAt di masa depan)
func (c *Concept) Create(ctx context.Context, s Spec) (Voucher, error) {
	code := NormalizeCode(s.Code)
	if len(code) < 3 || len(code) > 30 || s.Quota <= 0 || s.MinAmount < 0 || !s.ExpiresAt.After(c.now()) {
		return Voucher{}, ErrInvalidInput
	}
	switch {
	case s.Percent == 0 && s.Discount > 0 && s.MaxDiscount == 0: // nominal
	case s.Percent >= 1 && s.Percent <= 100 && s.MaxDiscount > 0 && s.Discount == 0: // persen
	default:
		return Voucher{}, ErrInvalidInput
	}
	if _, err := c.q.GetVoucherByCode(ctx, code); err == nil {
		return Voucher{}, ErrCodeTaken
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return Voucher{}, err
	}
	var o pgtype.Int8
	if s.Owner != nil {
		o = pgtype.Int8{Int64: *s.Owner, Valid: true}
	}
	v, err := c.q.CreateVoucher(ctx, CreateVoucherParams{
		Code: code, Discount: s.Discount, Percent: s.Percent, MaxDiscount: s.MaxDiscount,
		MinAmount: s.MinAmount, Quota: s.Quota, ExpiresAt: ts(s.ExpiresAt), OwnerID: o,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Voucher{}, ErrCodeTaken
	}
	return v, err
}

// redeem — requires: voucher ada, active, belum kedaluwarsa, quota > 0, user belum memakainya,
// amount >= minAmount (+ jika voucher punya owner, owner harus user yang sama)
// effects: Redemption dibuat; quota berkurang 1; mengembalikan discount untuk nilai amount
// amount hanyalah angka nilai pembelian dari pemanggil; Voucher tidak mengenal Order.
func (c *Concept) Redeem(ctx context.Context, code string, user, order, amount int64) (int64, error) {
	v, err := c.q.GetVoucherByCode(ctx, NormalizeCode(code))
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	switch {
	case !v.Active:
		return 0, ErrInactive
	case !c.now().Before(v.ExpiresAt.Time):
		return 0, ErrExpired
	case v.OwnerID.Valid && v.OwnerID.Int64 != user:
		return 0, ErrNotOwner
	case v.Quota <= 0:
		return 0, ErrQuotaExhausted
	case amount < v.MinAmount:
		return 0, ErrBelowMinimum
	}
	discount := v.DiscountFor(amount)
	if discount <= 0 {
		return 0, ErrBelowMinimum
	}
	// UPDATE atomik "WHERE quota > 0": aman dari dua user yang menebus kuota terakhir bersamaan
	if _, err := c.q.DecrementQuota(ctx, v.ID); errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrQuotaExhausted
	} else if err != nil {
		return 0, err
	}
	// UNIQUE (voucher_id, user_id) menjamin satu user tidak bisa memakai voucher yang sama dua kali
	_, err = c.q.CreateRedemption(ctx, CreateRedemptionParams{VoucherID: v.ID, UserID: user, OrderID: order})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return 0, ErrAlreadyRedeemed
	}
	if err != nil {
		return 0, err
	}
	return discount, nil
}

// release — requires: ada Redemption untuk order itu
// effects: Redemption dihapus; quota voucher bertambah 1
func (c *Concept) Release(ctx context.Context, order int64) error {
	rows, err := c.q.DeleteRedemptionsByOrder(ctx, order)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return ErrNoRedemption
	}
	for _, r := range rows {
		if err := c.q.RestoreQuota(ctx, r.VoucherID); err != nil {
			return err
		}
	}
	return nil
}

// ---- Pembacaan (bukan action pada spec) ----

// HasRedemption dipakai sync ReleaseVoucherOnCancel pada klausa where.
func (c *Concept) HasRedemption(ctx context.Context, order int64) (bool, error) {
	rows, err := c.q.ListRedemptionsByOrder(ctx, order)
	return len(rows) > 0, err
}

func (c *Concept) List(ctx context.Context, limit, offset int32) ([]Voucher, int64, error) {
	items, err := c.q.ListVouchers(ctx, ListVouchersParams{PageLimit: limit, PageOffset: offset})
	if err != nil {
		return nil, 0, err
	}
	total, err := c.q.CountVouchers(ctx)
	return items, total, err
}

// UsableByOwner: voucher milik user yang masih bisa dipakai.
func (c *Concept) UsableByOwner(ctx context.Context, owner int64) ([]Voucher, error) {
	return c.q.ListUsableVouchersByOwner(ctx, ListUsableVouchersByOwnerParams{OwnerID: owner, Now: ts(c.now())})
}

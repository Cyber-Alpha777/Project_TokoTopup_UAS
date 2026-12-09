package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"vouchstore/internal/auth"
	"vouchstore/internal/concepts/admincatalog"
	"vouchstore/internal/config"
	"vouchstore/internal/syncs"
)

// Integration test: router + handler + syncs + PostgreSQL asli, lewat HTTP (httptest).
// Dijalankan hanya bila TEST_DATABASE_URL di-set (database test yang sudah dimigrasi).

type env struct {
	t    *testing.T
	srv  *httptest.Server
	pool *pgxpool.Pool
}

func newEnv(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL belum di-set")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	cfg := config.Config{
		JWTSecret:      strings.Repeat("k", 32),
		FrontendOrigin: "http://localhost:3000",
	}
	h := NewHandler(admincatalog.NewConcept(pool), auth.NewService(pool), syncs.NewService(pool), cfg)
	srv := httptest.NewServer(NewRouter(h))
	t.Cleanup(srv.Close)
	return &env{t: t, srv: srv, pool: pool}
}

// client = satu "browser" dengan cookie sendiri.
type client struct {
	e *env
	c *http.Client
}

func (e *env) newClient() *client {
	jar, _ := cookiejar.New(nil)
	return &client{e: e, c: &http.Client{Jar: jar}}
}

// do mengirim request JSON dan mengembalikan status + body (sebagai map).
func (c *client) do(method, path string, body any) (int, map[string]any) {
	c.e.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req, err := http.NewRequest(method, c.e.srv.URL+path, &buf)
	if err != nil {
		c.e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://localhost:3000")
	res, err := c.c.Do(req)
	if err != nil {
		c.e.t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func jid(m map[string]any) int64 { return int64(m["id"].(float64)) }

// register membuat akun member baru (email unik) dan otomatis login (cookie sesi).
func (c *client) register(prefix string) (email string, userID int64) {
	c.e.t.Helper()
	email = fmt.Sprintf("%s-%d@example.com", prefix, time.Now().UnixNano())
	status, u := c.do("POST", "/api/v1/auth/register", map[string]any{
		"name": "Tester", "email": email, "password": "password123",
		"birth_date": "2004-05-05", "whatsapp": "081234567890",
	})
	if status != http.StatusCreated {
		c.e.t.Fatalf("register: status %d, body %v", status, u)
	}
	return email, jid(u)
}

// makeAdmin menaikkan role langsung di database (tidak ada endpoint untuk ini, memang disengaja).
func (e *env) makeAdmin(userID int64) {
	e.t.Helper()
	if _, err := e.pool.Exec(context.Background(), "UPDATE users SET role = 'admin' WHERE id = $1", userID); err != nil {
		e.t.Fatal(err)
	}
}

// seedProduct membuat game + produk lewat endpoint admin.
func seedProduct(t *testing.T, admin *client) (productID int64) {
	t.Helper()
	status, g := admin.do("POST", "/api/v1/admin/games", map[string]any{"name": fmt.Sprintf("Game IT %d", time.Now().UnixNano())})
	if status != http.StatusCreated {
		t.Fatalf("add game: %d %v", status, g)
	}
	status, p := admin.do("POST", fmt.Sprintf("/api/v1/admin/games/%d/products", jid(g)),
		map[string]any{"label": "100 Diamonds", "price": 15000})
	if status != http.StatusCreated {
		t.Fatalf("add product: %d %v", status, p)
	}
	return jid(p)
}

// ---- Fitur: Order dan Payment ----

// Alur penuh: admin siapkan produk -> member pesan -> bayar -> admin konfirmasi -> admin selesaikan.
func TestIntegration_OrderPaymentFlow(t *testing.T) {
	e := newEnv(t)

	admin := e.newClient()
	_, adminID := admin.register("admin-it")
	e.makeAdmin(adminID)
	productID := seedProduct(t, admin)

	member := e.newClient()
	member.register("member-it")

	status, order := member.do("POST", "/api/v1/orders", map[string]any{"product_id": productID, "in_game_id": "12345"})
	if status != http.StatusCreated || order["status"] != "pending" {
		t.Fatalf("buat order: %d %v", status, order)
	}
	orderID := jid(order)

	status, pay := member.do("POST", fmt.Sprintf("/api/v1/orders/%d/payments", orderID), map[string]any{"method": "QRIS"})
	if status != http.StatusCreated {
		t.Fatalf("mulai pembayaran: %d %v", status, pay)
	}

	// PAYMENT_SIMULATION=false di test ini: member tidak boleh mengonfirmasi sendiri.
	if status, _ = member.do("POST", fmt.Sprintf("/api/v1/payments/%d/confirm", jid(pay)), nil); status != http.StatusForbidden {
		t.Fatalf("member konfirmasi sendiri: harap 403, dapat %d", status)
	}

	if status, _ = admin.do("POST", fmt.Sprintf("/api/v1/payments/%d/confirm", jid(pay)), nil); status != http.StatusOK {
		t.Fatalf("admin konfirmasi: %d", status)
	}
	status, got := member.do("GET", fmt.Sprintf("/api/v1/orders/%d", orderID), nil)
	if status != http.StatusOK || got["status"] != "sending" {
		t.Fatalf("setelah dibayar status harus sending: %d %v", status, got)
	}

	status, done := admin.do("POST", fmt.Sprintf("/api/v1/admin/orders/%d/complete", orderID), nil)
	if status != http.StatusOK || done["status"] != "completed" {
		t.Fatalf("selesaikan order: %d %v", status, done)
	}
}

// Order dibatalkan, lalu tidak bisa dibayar.
func TestIntegration_CancelOrderBlocksPayment(t *testing.T) {
	e := newEnv(t)
	admin := e.newClient()
	_, adminID := admin.register("admin-it")
	e.makeAdmin(adminID)
	productID := seedProduct(t, admin)

	member := e.newClient()
	member.register("member-it")
	_, order := member.do("POST", "/api/v1/orders", map[string]any{"product_id": productID, "in_game_id": "12345"})
	orderID := jid(order)

	if status, _ := member.do("POST", fmt.Sprintf("/api/v1/orders/%d/cancel", orderID), nil); status != http.StatusOK {
		t.Fatalf("batalkan order: %d", status)
	}
	status, _ := member.do("POST", fmt.Sprintf("/api/v1/orders/%d/payments", orderID), map[string]any{"method": "QRIS"})
	if status < 400 {
		t.Fatalf("order yang dibatalkan tidak boleh dibayar, dapat status %d", status)
	}
}

// ---- Fitur: Autentikasi dan Otorisasi ----

func TestIntegration_AuthRegisterLoginMe(t *testing.T) {
	e := newEnv(t)
	c := e.newClient()
	email, _ := c.register("auth-it")

	other := e.newClient()
	status, me := other.do("POST", "/api/v1/auth/login", map[string]any{"email": email, "password": "password123"})
	if status != http.StatusOK || me["role"] != "member" {
		t.Fatalf("login: %d %v", status, me)
	}
	if status, _ = other.do("GET", "/api/v1/auth/me", nil); status != http.StatusOK {
		t.Fatalf("me setelah login: %d", status)
	}
	if status, _ = e.newClient().do("POST", "/api/v1/auth/login", map[string]any{"email": email, "password": "salah-total"}); status != http.StatusUnauthorized {
		t.Fatalf("password salah: harap 401, dapat %d", status)
	}
}

// Otorisasi: guest -> 401, member -> 403, admin -> 200 pada endpoint admin.
func TestIntegration_AdminEndpointAuthorization(t *testing.T) {
	e := newEnv(t)

	guest := e.newClient()
	if status, _ := guest.do("GET", "/api/v1/admin/orders", nil); status != http.StatusUnauthorized {
		t.Errorf("guest: harap 401, dapat %d", status)
	}

	member := e.newClient()
	member.register("member-it")
	if status, _ := member.do("GET", "/api/v1/admin/orders", nil); status != http.StatusForbidden {
		t.Errorf("member: harap 403, dapat %d", status)
	}
	if status, _ := member.do("POST", "/api/v1/admin/games", map[string]any{"name": "Game Gelap"}); status != http.StatusForbidden {
		t.Errorf("member membuat game: harap 403, dapat %d", status)
	}

	admin := e.newClient()
	_, adminID := admin.register("admin-it")
	e.makeAdmin(adminID)
	if status, _ := admin.do("GET", "/api/v1/admin/orders", nil); status != http.StatusOK {
		t.Errorf("admin: harap 200, dapat %d", status)
	}
}

// Member tidak boleh melihat pesanan milik member lain.
func TestIntegration_OrderOwnership(t *testing.T) {
	e := newEnv(t)
	admin := e.newClient()
	_, adminID := admin.register("admin-it")
	e.makeAdmin(adminID)
	productID := seedProduct(t, admin)

	owner := e.newClient()
	owner.register("owner-it")
	_, order := owner.do("POST", "/api/v1/orders", map[string]any{"product_id": productID, "in_game_id": "12345"})

	intruder := e.newClient()
	intruder.register("intruder-it")
	status, _ := intruder.do("GET", fmt.Sprintf("/api/v1/orders/%d", jid(order)), nil)
	if status != http.StatusForbidden && status != http.StatusNotFound {
		t.Fatalf("member lain membuka order orang lain: harap 403/404, dapat %d", status)
	}
}

// ---- Fitur: Katalog ----

func TestIntegration_CatalogPublicAndAdminManage(t *testing.T) {
	e := newEnv(t)
	if status, _ := e.newClient().do("GET", "/api/v1/catalog", nil); status != http.StatusOK {
		t.Fatalf("katalog publik: %d", status)
	}

	admin := e.newClient()
	_, adminID := admin.register("admin-it")
	e.makeAdmin(adminID)
	productID := seedProduct(t, admin)

	status, p := admin.do("PATCH", fmt.Sprintf("/api/v1/admin/products/%d", productID), map[string]any{"price": 20000})
	if status != http.StatusOK {
		t.Fatalf("ubah harga: %d %v", status, p)
	}
	if status, _ = admin.do("PATCH", fmt.Sprintf("/api/v1/admin/products/%d", productID), map[string]any{"price": -5}); status != http.StatusBadRequest {
		t.Fatalf("harga negatif: harap 400, dapat %d", status)
	}
}

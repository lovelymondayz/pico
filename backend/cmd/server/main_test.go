package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"pico/internal/config"
	"pico/internal/repository"
	"pico/internal/service"
	"pico/internal/storage"
	"pico/internal/util"

	"github.com/gin-gonic/gin"
)

type app struct {
	*gin.Engine
	db       *repository.DB
	services *service.Services
	visitors int
}

// testApp needs a throwaway PostgreSQL: TEST_DB_PORT on 127.0.0.1, user postgres, password test, database pico.
// The repository tests use the same database, so run all tests with: go test -p 1 ./...
func testApp(t *testing.T) *app {
	t.Helper()
	db := testDB(t)
	if err := repository.RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{JWTSecret: "test-secret", JWTExpiryHours: 3600e9, CORSOrigins: "http://localhost", MaxUploadBytes: 1 << 20,
		ImageMaxWidth: 100, ImageQuality: 70, ThumbnailWidth: 10, RateLimitRequests: 1000, RateLimitWindow: 60e9}
	store, err := storage.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	services := service.NewServices(repository.NewRepositories(db), store, util.NewImageProcessor(cfg.MaxUploadBytes), util.NewQRGenerator(), cfg)
	return &app{Engine: newRouter(cfg, services), db: db, services: services}
}

// testDB is an empty database.
func testDB(t *testing.T) *repository.DB {
	t.Helper()
	if os.Getenv("TEST_DB_PORT") == "" {
		t.Skip("TEST_DB_PORT not set")
	}
	db, err := repository.NewDB("postgres://postgres:test@127.0.0.1:" + os.Getenv("TEST_DB_PORT") + "/pico?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if _, err := db.Pool().Exec(t.Context(), "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	return db
}

func (a *app) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := a.db.Pool().Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

// call sends JSON from a new address each time, so the rate limits stay out of the way.
func (a *app) call(method, path, token string, body any) (int, map[string]any) {
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return a.send(req)
}

func (a *app) send(req *http.Request) (int, map[string]any) {
	a.visitors++
	req.RemoteAddr = fmt.Sprintf("203.0.113.%d:1000", a.visitors)
	w := httptest.NewRecorder()
	a.ServeHTTP(w, req)
	var res map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	return w.Code, res
}

func TestLoginIsLimitedPerAddress(t *testing.T) {
	a := testApp(t)
	login := func(remote, forwarded string) int {
		req := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader([]byte(`{"email":"x@example.com","password":"guess"}`)))
		req.RemoteAddr = remote + ":1000"
		req.Header.Set("X-Forwarded-For", forwarded)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, req)
		return w.Code
	}
	// 203.0.113.9 invents addresses, directly and through the tunnel, which appends the real one.
	for i := range 5 {
		if code := login("172.18.0.5", fmt.Sprintf("198.51.100.%d, 203.0.113.9", i)); code != 401 {
			t.Fatalf("attempt %d: got %d, want 401", i+1, code)
		}
	}
	if code := login("172.18.0.5", "198.51.100.99, 203.0.113.9"); code != 429 {
		t.Errorf("6th attempt through the tunnel: got %d, want 429", code)
	}
	if code := login("203.0.113.9", "198.51.100.98"); code != 429 {
		t.Errorf("6th attempt, direct: got %d, want 429", code)
	}
	if code := login("172.18.0.5", "203.0.113.10"); code != 401 {
		t.Errorf("another visitor: got %d, want 401", code)
	}
}

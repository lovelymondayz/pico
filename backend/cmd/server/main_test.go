package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"testing"

	"pico/internal/config"
	"pico/internal/model"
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

// host is a registered business with one open event.
type host struct{ user, business, token, event, slug string }

func (a *app) host(t *testing.T, name string) host {
	t.Helper()
	email := name + "@example.com"
	code, res := a.call("POST", "/api/v1/auth/register", "", gin.H{"email": email, "password": "secret-1", "name": name, "business_name": name})
	if code != 201 {
		t.Fatalf("register: %d %v", code, res)
	}
	h := host{user: res["user"].(map[string]any)["id"].(string), business: res["business"].(map[string]any)["id"].(string), token: res["token"].(string)}
	code, res = a.call("POST", "/api/v1/business/events", h.token, gin.H{"name": name, "guest_photo_limit": 2})
	if code != 201 {
		t.Fatalf("create event: %d %v", code, res)
	}
	event := res["event"].(map[string]any)
	h.event, h.slug = event["id"].(string), event["slug"].(string)
	return h
}

func (a *app) admin(t *testing.T) string {
	t.Helper()
	token, err := a.services.Auth.GenerateToken(&model.User{ID: "00000000-0000-0000-0000-000000000001", Role: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func (a *app) guest(t *testing.T, slug string) string {
	t.Helper()
	code, res := a.call("POST", "/api/v1/e/"+slug+"/guest", "", gin.H{"name": "Guest"})
	if code != 200 {
		t.Fatalf("guest: %d %v", code, res)
	}
	return res["token"].(string)
}

func (a *app) upload(slug, guest string) (int, map[string]any) {
	return a.uploadFile(slug, guest, jpegFile())
}

func (a *app) uploadFile(slug, guest string, data []byte) (int, map[string]any) {
	return a.send(uploadRequest(slug, guest, data))
}

func uploadRequest(slug, guest string, data []byte) *http.Request {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, _ := form.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {`form-data; name="photo"; filename="a.jpg"`},
		"Content-Type":        {"image/jpeg"},
	})
	_, _ = part.Write(data)
	_ = form.Close()
	req := httptest.NewRequest("POST", "/api/v1/e/"+slug+"/upload", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("X-Guest-Token", guest)
	return req
}

func jpegFile() []byte {
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 20, 20)), nil)
	return buf.Bytes()
}

func TestSuspendedBusinessIsBlockedAndRestored(t *testing.T) {
	a := testApp(t)
	// One business with a subscription, one without.
	withPlan, without := a.host(t, "aa"), a.host(t, "bb")
	a.exec(t, "DELETE FROM subscriptions WHERE business_id = $1", without.business)
	other := a.host(t, "cc")
	admin := a.admin(t)

	for _, h := range []struct {
		host
		email string
	}{{withPlan, "aa@example.com"}, {without, "bb@example.com"}} {
		guest := a.guest(t, h.slug)
		check := func(state string, want map[string]int) {
			t.Helper()
			got := map[string]int{}
			got["login"], _ = a.call("POST", "/api/v1/auth/login", "", gin.H{"email": h.email, "password": "secret-1"})
			got["wrong password"], _ = a.call("POST", "/api/v1/auth/login", "", gin.H{"email": h.email, "password": "nope"})
			got["old token"], _ = a.call("GET", "/api/v1/business/events", h.token, nil)
			got["join"], _ = a.call("POST", "/api/v1/e/"+h.slug+"/guest", "", gin.H{"name": "x"})
			got["upload"], _ = a.upload(h.slug, guest)
			got["gallery"], _ = a.call("GET", "/api/v1/e/"+h.slug+"/photos", "", nil)
			for action, code := range want {
				if got[action] != code {
					t.Errorf("%s, %s, %s: got %d, want %d", h.email, state, action, got[action], code)
				}
			}
		}
		suspend := func(on bool) {
			t.Helper()
			if code, res := a.call("PUT", "/api/v1/admin/businesses/"+h.business+"/suspend", admin, gin.H{"suspended": on}); code != 200 {
				t.Fatalf("suspend %v: %d %v", on, code, res)
			}
		}
		active := map[string]int{"login": 200, "wrong password": 401, "old token": 200, "join": 200, "upload": 201, "gallery": 200}
		check("before", active)
		suspend(true)
		check("suspended", map[string]int{"login": 403, "wrong password": 401, "old token": 403, "join": 403, "upload": 403, "gallery": 200})
		if code, _ := a.call("POST", "/api/v1/business/events", h.token, gin.H{"name": "x"}); code != 403 {
			t.Errorf("%s creates an event while suspended: got %d, want 403", h.email, code)
		}
		suspend(false)
		check("restored", active)
	}
	if code, _ := a.call("GET", "/api/v1/business/events", other.token, nil); code != 200 {
		t.Errorf("another business: got %d, want 200", code)
	}
	if code, _ := a.call("PUT", "/api/v1/admin/businesses/"+other.user+"/suspend", admin, gin.H{"suspended": true}); code != 404 {
		t.Errorf("unknown business: got %d, want 404", code)
	}
}

func TestClosedEventIsOnlyForItsOwner(t *testing.T) {
	a := testApp(t)
	h, other := a.host(t, "aa"), a.host(t, "bb")
	guest := a.guest(t, h.slug)
	code, res := a.upload(h.slug, guest)
	if code != 201 {
		t.Fatalf("upload: %d %v", code, res)
	}
	photo := res["photo"].(map[string]any)["id"].(string)

	paths := []string{"", "/photos", "/photos?search=a", "/photos/mine?token=" + guest, "/photos/" + photo}
	for _, path := range paths {
		if code, res := a.call("GET", "/api/v1/e/"+h.slug+path, "", nil); code != 200 {
			t.Errorf("open %q: got %d, want 200: %v", path, code, res)
		}
	}
	if code, res := a.call("DELETE", "/api/v1/business/events/"+h.event, h.token, nil); code != 200 {
		t.Fatalf("close: %d %v", code, res)
	}
	for _, path := range append(paths, "/photos/stream") {
		if code, _ := a.call("GET", "/api/v1/e/"+h.slug+path, "", nil); code != 410 {
			t.Errorf("closed %q: got %d, want 410", path, code)
		}
	}
	if code, _ := a.call("GET", "/api/v1/events/"+h.event, "", nil); code != 410 {
		t.Errorf("closed, by id: got %d, want 410", code)
	}
	code, res = a.call("GET", "/api/v1/business/events/"+h.event+"/photos", h.token, nil)
	if code != 200 || res["total"] != 1.0 || len(res["photos"].([]any)) != 1 {
		t.Errorf("owner: %d %v, want the photo", code, res)
	}
	if code, _ := a.call("GET", "/api/v1/business/events/"+h.event+"/photos", other.token, nil); code != 403 {
		t.Errorf("another owner: got %d, want 403", code)
	}
}

const seedAdmin = "admin@pico.app"

func (a *app) canLogIn(email, password string) bool {
	code, _ := a.call("POST", "/api/v1/auth/login", "", gin.H{"email": email, "password": password})
	return code == 200
}

func TestNewInstallHasNoKnownAdminPassword(t *testing.T) {
	a := testApp(t)
	var disabled bool
	if err := a.db.Pool().QueryRow(t.Context(), "SELECT password_hash = '!' FROM users WHERE email = $1", seedAdmin).Scan(&disabled); err != nil || !disabled {
		t.Errorf("the seeded admin still has the public hash (%v)", err)
	}
	for _, password := range []string{"admin123", "password", "!", ""} {
		if a.canLogIn(seedAdmin, password) {
			t.Errorf("the seeded admin can sign in with %q", password)
		}
	}
	ensure := func(email, password string) error { return a.services.Admin.EnsureAdmin(t.Context(), email, password) }
	if ensure("", "") == nil {
		t.Error("no warning without an admin")
	}
	a.host(t, "aa")
	if ensure("aa@example.com", "first-password") == nil {
		t.Error("a business account was turned into the admin")
	}
	for _, password := range []string{"first-password", "second-password"} {
		if err := ensure(seedAdmin, password); err != nil {
			t.Fatal(err)
		}
	}
	if !a.canLogIn(seedAdmin, "first-password") || a.canLogIn(seedAdmin, "second-password") {
		t.Error("want the first password, kept on the next start")
	}
}

func TestFirstAdminWithAnotherEmail(t *testing.T) {
	a := testApp(t)
	if err := a.services.Admin.EnsureAdmin(t.Context(), "root@example.com", "first-password"); err != nil {
		t.Fatal(err)
	}
	if !a.canLogIn("root@example.com", "first-password") || a.canLogIn(seedAdmin, "first-password") {
		t.Error("want only root@example.com to sign in")
	}
}

// An existing database has 001 and 002 applied.
func TestMigrationsKeepAChangedAdminPassword(t *testing.T) {
	a := testApp(t)
	hash, err := a.services.Auth.HashPassword("changed-password")
	if err != nil {
		t.Fatal(err)
	}
	a.exec(t, "DELETE FROM schema_migrations WHERE filename > '003'")
	a.exec(t, "UPDATE users SET password_hash = $1 WHERE email = $2", hash, seedAdmin)
	if err := repository.RunMigrations(a.db); err != nil {
		t.Fatal(err)
	}
	if err := a.services.Admin.EnsureAdmin(t.Context(), seedAdmin, "from-environment"); err != nil {
		t.Fatal(err)
	}
	if !a.canLogIn(seedAdmin, "changed-password") || a.canLogIn(seedAdmin, "from-environment") {
		t.Error("the changed password was replaced")
	}
}

func TestPhotoLimitPerGuest(t *testing.T) {
	a := testApp(t)
	h := a.host(t, "aa") // 2 photos per guest
	guest := a.guest(t, h.slug)

	// A failed upload does not use up a place.
	for range 3 {
		if code, _ := a.uploadFile(h.slug, guest, []byte("not a photo")); code != 400 {
			t.Fatalf("broken file: got %d, want 400", code)
		}
	}

	codes := make(chan int)
	for range 6 {
		go func() {
			req := uploadRequest(h.slug, guest, jpegFile())
			w := httptest.NewRecorder()
			a.ServeHTTP(w, req)
			codes <- w.Code
		}()
	}
	got := map[int]int{}
	for range 6 {
		got[<-codes]++
	}
	if got[201] != 2 || got[403] != 4 {
		t.Errorf("6 uploads at once with a limit of 2: got %v, want 2 x 201 and 4 x 403", got)
	}

	if code, _ := a.upload(h.slug, "made-up-token"); code != 401 {
		t.Errorf("made-up token: got %d, want 401", code)
	}
	if code, res := a.upload(h.slug, a.guest(t, h.slug)); code != 201 {
		t.Errorf("another guest: got %d, want 201: %v", code, res)
	}

	// The owner removes one photo, twice: one place is free again.
	_, res := a.call("GET", "/api/v1/e/"+h.slug+"/photos/mine?token="+guest, "", nil)
	photos := res["photos"].([]any)
	if len(photos) == 0 {
		t.Fatal("no photos")
	}
	path := "/api/v1/business/events/" + h.event + "/photos/" + photos[0].(map[string]any)["id"].(string)
	for i, want := range []int{200, 400} {
		if code, _ := a.call("DELETE", path, h.token, nil); code != want {
			t.Errorf("delete %d: got %d, want %d", i+1, code, want)
		}
	}
	for i, want := range []int{201, 403} {
		if code, _ := a.upload(h.slug, guest); code != want {
			t.Errorf("upload %d after the delete: got %d, want %d", i+1, code, want)
		}
	}

	// Photos from before the counter worked are counted by the migration.
	a.exec(t, "UPDATE guests SET photo_count = 0")
	a.exec(t, "DELETE FROM schema_migrations WHERE filename > '005'")
	if err := repository.RunMigrations(a.db); err != nil {
		t.Fatal(err)
	}
	if code, _ := a.upload(h.slug, guest); code != 403 {
		t.Errorf("upload after the migration: got %d, want 403", code)
	}
}

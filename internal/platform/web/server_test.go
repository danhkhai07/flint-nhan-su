package web_test

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"io/fs"

	"flintsoftware.vn/flint-nhan-su/internal/platform/config"
	"flintsoftware.vn/flint-nhan-su/internal/platform/database"
	"flintsoftware.vn/flint-nhan-su/internal/platform/password"
	"flintsoftware.vn/flint-nhan-su/internal/platform/router"
	"flintsoftware.vn/flint-nhan-su/internal/platform/session"
	"flintsoftware.vn/flint-nhan-su/internal/platform/web"
	"flintsoftware.vn/flint-nhan-su/internal/suite"
)

func serve(t *testing.T, typed string) func(method, path, body string, headers ...string) *httptest.ResponseRecorder {
	ctx := context.Background()
	file := []byte(`{"brand":{"name":"Shop \"Anh & Em\"","accent":"#123456"}}`)
	cfg, err := config.Parse(file)
	if err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(t.TempDir() + "/a.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s, err := suite.New(ctx, db, cfg, file, nil)
	if err != nil {
		t.Fatal(err)
	}
	verifier := ""
	if typed != "" {
		verifier, _ = password.Hash(typed)
	}
	gate, err := web.NewSharedPassword(session.Store{DB: db}, verifier)
	if err != nil {
		t.Fatal(err)
	}
	answer := func(ctx context.Context, req *router.Request, _ *config.Person) router.Response {
		return s.Answer(ctx, req, &config.Person{ID: "chu", Name: "Chủ", Role: "owner", Can: []string{"staff", "payroll"}})
	}
	files := fstest.MapFS{"index.html": {Data: []byte("<title>%NAME%</title>%ACCENT%")}, "assets/a.js": {Data: []byte("1")}, ".secret": {Data: []byte("x")}}
	handler := &web.Server{Config: s.Config, Answer: answer, Gate: gate, Files: []fs.FS{files}, Ready: func(context.Context) error { return nil }}
	return func(method, path, body string, headers ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://shop.example"+path, strings.NewReader(body))
		for i := 0; i < len(headers); i += 2 {
			r.Header.Set(headers[i], headers[i+1])
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
}

func expect(t *testing.T, w *httptest.ResponseRecorder, status int, text string) {
	t.Helper()
	if w.Code != status || !strings.Contains(w.Body.String(), text) {
		t.Fatalf("want %d with %q, got %d %s", status, text, w.Code, w.Body)
	}
}

func TestSignIn(t *testing.T) {
	call := serve(t, "dung-roi")
	expect(t, call("GET", "/api/hr/employees", ""), 401, "Đăng nhập")
	expect(t, call("GET", "/api/config", ""), 200, `"auth":{"mode":"password","signedIn":false,"setup":false}`)
	plain := call("POST", "/api/login", `{"password":"dung-roi"}`)
	expect(t, plain, 200, "")
	cookie := plain.Header().Get("Set-Cookie")
	if strings.Contains(cookie, "Secure") || !strings.Contains(cookie, "HttpOnly") {
		t.Fatal(cookie)
	}
	if c := call("POST", "/api/login", `{"password":"dung-roi"}`, "X-Forwarded-Proto", "https").Header().Get("Set-Cookie"); !strings.Contains(c, "Secure") {
		t.Fatal(c)
	}
	value, _, _ := strings.Cut(cookie, ";")
	expect(t, call("GET", "/api/hr/employees", "", "Cookie", value), 200, `"rows":[]`)
	expect(t, call("POST", "/api/demo/reset", "", "Cookie", value), 404, "")
	for range 5 {
		expect(t, call("POST", "/api/login", `{"password":"sai"}`), 401, "")
	}
	expect(t, call("POST", "/api/login", `{"password":"dung-roi"}`), 429, "giây")
}

func TestRequests(t *testing.T) {
	call := serve(t, "")
	for _, origin := range []string{"null", "http://evil.example"} {
		expect(t, call("POST", "/api/hr/employees", `{"name":"x"}`, "Origin", origin), 403, "")
	}
	expect(t, call("POST", "/api/hr/employees", `{"name":"An","code":"K01","start_day":"2026-01-01"}`, "Origin", "http://shop.example"), 201, "id")
	expect(t, call("POST", "/api/hr/employees", `{"name":"x","code":"K01","start_day":"2026-01-01"}`), 400, "đã dùng")
	expect(t, call("GET", "/api/none", ""), 404, "")
	expect(t, call("POST", "/api/hr/employees", `[1]`), 400, "")
	expect(t, call("POST", "/api/hr/employees", strings.Repeat(" ", 600_000)), 413, "")
}

func TestPages(t *testing.T) {
	call := serve(t, "")
	expect(t, call("GET", "/nhan-vien", ""), 200, "<title>Shop &#34;Anh &amp; Em&#34;</title>#123456")
	expect(t, call("GET", "/assets/a.js", ""), 200, "1")
	expect(t, call("GET", "/assets/old.js", ""), 404, "") // an old page must not get html for a script
	expect(t, call("GET", "/.secret", ""), 200, "<title>")
	expect(t, call("GET", "/manifest.webmanifest", ""), 200, `"theme_color":"#123456"`)
	expect(t, call("GET", "/healthz", ""), 200, "ok")
}

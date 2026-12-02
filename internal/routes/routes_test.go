package routes

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"visitor-guard/config"
	userdto "visitor-guard/internal/dto/user"
	user "visitor-guard/internal/models/user"
	authsrv "visitor-guard/internal/services/auth"
	"visitor-guard/internal/utils/database"
)

const password = "rahasia-sekali-1"

type fixture struct {
	t      *testing.T
	app    *App
	conn   *sql.DB
	cfg    config.Config
	offset time.Duration
}

func setup(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{t: t, cfg: config.Config{DataDir: t.TempDir()}}
	var err error
	if f.conn, err = config.ConnectDB(context.Background(), f.cfg.DataDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.conn.Close() })
	f.app, err = New(f.conn, f.cfg, fstest.MapFS{}, func() time.Time { return time.Now().Add(f.offset) })
	if err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"super", "admin", "resepsionis", "auditor"} {
		req := userdto.SaveRequest{Username: name, Email: name + "@example.test", Name: name, Password: password, RoleID: int64(i + 1), Active: true}
		if _, err := f.app.Users.Create(context.Background(), user.System(), req); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f *fixture) do(r *http.Request, cookie *http.Cookie) *http.Response {
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	f.app.Handler.ServeHTTP(w, r)
	return w.Result()
}

func (f *fixture) send(method, path, body string, cookie *http.Cookie) *http.Response {
	return f.do(httptest.NewRequest(method, path, strings.NewReader(body)), cookie)
}

func (f *fixture) expect(want int, method, path, body string, cookie *http.Cookie) {
	f.t.Helper()
	res := f.send(method, path, body, cookie)
	if res.StatusCode != want {
		f.t.Errorf("%s %s = %d, want %d: %s", method, path, res.StatusCode, want, read(res))
	}
}

func (f *fixture) attempt(identifier, pass string) *http.Response {
	return f.send("POST", "/api/login", fmt.Sprintf(`{"identifier":%q,"password":%q}`, identifier, pass), nil)
}

func (f *fixture) login(name string) *http.Cookie {
	f.t.Helper()
	res := f.attempt(name, password)
	if res.StatusCode != 200 {
		f.t.Fatalf("login %s = %d", name, res.StatusCode)
	}
	return res.Cookies()[0]
}

func (f *fixture) checkIn(cookie *http.Cookie, override map[string]string) *http.Response {
	fields := map[string]string{
		"document_type": "ktp", "identity_number": "3174051208920003", "name": "=cmd()", "category": "data_center",
		"host": "PIC", "purpose": "Servis", "verified": "true",
	}
	var content bytes.Buffer
	png.Encode(&content, image.NewGray(image.Rect(0, 0, 4, 4)))
	picture := content.String()
	for k, v := range override {
		fields[k] = v
	}
	if p, ok := override["photo"]; ok {
		picture = p
		delete(fields, "photo")
	}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for k, v := range fields {
		form.WriteField(k, v)
	}
	part, _ := form.CreateFormFile("photo", "x.png")
	io.WriteString(part, picture)
	form.Close()
	r := httptest.NewRequest("POST", "/api/visits", &body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	return f.do(r, cookie)
}

func read(res *http.Response) string {
	data, _ := io.ReadAll(res.Body)
	return string(data)
}

func TestSession(t *testing.T) {
	f := setup(t)
	for _, id := range []string{"SUPER", "super@example.test"} {
		c := f.login(id)
		if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode {
			t.Fatalf("unsafe cookie %+v", c)
		}
		f.expect(200, "GET", "/api/me", "", c)
		f.expect(204, "POST", "/api/logout", "", c)
		f.expect(401, "GET", "/api/me", "", c)
	}
	c := f.login("super")
	f.offset = authsrv.SessionLength + time.Minute
	f.expect(401, "GET", "/api/me", "", c)
}

func TestLockout(t *testing.T) {
	for ids, afterLock := range map[[2]string]int{{"super", "super@example.test"}: 200, {"hantu", "hantu"}: 401} {
		f := setup(t)
		for i := range authsrv.MaxAttempts {
			if got := f.attempt(ids[i%2], "salah").StatusCode; got != 401 {
				t.Fatalf("%s attempt %d = %d", ids[0], i, got)
			}
		}
		if got := f.attempt(ids[0], password).StatusCode; got != 429 {
			t.Fatalf("%s locked = %d", ids[0], got)
		}
		f.offset = authsrv.LockDuration + time.Minute
		if got := f.attempt(ids[0], password).StatusCode; got != afterLock {
			t.Fatalf("%s after lock = %d", ids[0], got)
		}
	}
}

func TestRejectedRequests(t *testing.T) {
	f := setup(t)
	f.expect(400, "POST", "/api/login", `{"x":1}`, nil)
	f.expect(422, "POST", "/api/login", `{}`, nil)
	f.expect(404, "GET", "/api/unknown", "", nil)
	r := httptest.NewRequest("POST", "/api/login", strings.NewReader(`{}`))
	r.Header.Set("Origin", "https://evil.test")
	if got := f.do(r, nil).StatusCode; got != 403 {
		t.Errorf("foreign origin = %d", got)
	}
}

func TestPermissions(t *testing.T) {
	f := setup(t)
	cookies := map[string]*http.Cookie{}
	for _, name := range []string{"super", "admin", "resepsionis", "auditor"} {
		cookies[name] = f.login(name)
	}
	for _, tc := range []struct {
		method, path, body string
		allowed            string
	}{
		{"GET", "/api/dashboard", "", "super admin resepsionis auditor"},
		{"GET", "/api/dashboard?period=month", "", "super admin resepsionis auditor"},
		{"POST", "/api/visits/search", "{}", "super admin resepsionis auditor"},
		{"POST", "/api/visits/export", "{}", "super admin"},
		{"GET", "/api/users", "", "super admin"},
		{"GET", "/api/roles/options", "", "super admin"},
		{"GET", "/api/roles", "", "super"},
		{"GET", "/api/audit", "", "super admin auditor"},
	} {
		f.expect(401, tc.method, tc.path, tc.body, nil)
		for name, c := range cookies {
			want := 403
			if strings.Contains(tc.allowed, name) {
				want = 200
			}
			f.expect(want, tc.method, tc.path, tc.body, c)
		}
	}
}

func TestPrivilegeEscalation(t *testing.T) {
	f := setup(t)
	super, admin := f.login("super"), f.login("admin")
	body := func(name string, role int, extra string) string {
		return fmt.Sprintf(`{"username":%q,"email":"%s@example.test","name":"X","role_id":%d,"active":true,"password":%q}`, name, name, role, extra)
	}
	f.expect(403, "POST", "/api/users", body("baru", 1, password), admin)
	f.expect(403, "PUT", "/api/users/1", body("super", 1, password), admin)
	f.expect(403, "PUT", "/api/users/2", body("admin", 3, ""), admin)
	f.expect(201, "POST", "/api/users", body("baru", 3, password), admin)
	f.expect(409, "POST", "/api/users", body("baru", 3, password), admin)
	f.expect(422, "POST", "/api/users", body("baru2", 99, password), super)
	f.expect(403, "DELETE", "/api/users/1", "", super)
	f.expect(403, "PUT", "/api/roles/1", `{"name":"X","permissions":[]}`, super)

	f.expect(204, "PUT", "/api/roles/2", `{"name":"Admin","permissions":["role:update","role:view","user:view"]}`, super)
	f.expect(403, "PUT", "/api/roles/2", `{"name":"Admin","permissions":["role:update"]}`, admin)
	f.expect(403, "PUT", "/api/roles/3", `{"name":"Y","permissions":["role:view"]}`, admin)
	f.expect(422, "POST", "/api/roles", `{"name":"Z","permissions":["apa:saja"]}`, super)
	f.expect(409, "DELETE", "/api/roles/3", "", super)
	f.expect(201, "POST", "/api/roles", `{"name":"Kosong","permissions":[]}`, super)
	f.expect(204, "DELETE", "/api/roles/5", "", super)
}

func TestUserLifecycle(t *testing.T) {
	f := setup(t)
	super, auditor := f.login("super"), f.login("auditor")
	f.expect(204, "PUT", "/api/users/4", `{"username":"auditor","email":"auditor@example.test","name":"X","role_id":4,"active":false,"password":""}`, super)
	f.expect(401, "GET", "/api/me", "", auditor)
	if got := f.attempt("auditor", password).StatusCode; got != 401 {
		t.Errorf("inactive login = %d", got)
	}
	f.expect(204, "DELETE", "/api/users/4", "", super)
	f.expect(404, "DELETE", "/api/users/4", "", super)

	system := user.System()
	system.ID = 99
	if err := f.app.Users.Delete(context.Background(), system, 1); err == nil {
		t.Error("last super admin was deleted")
	}
	if _, err := f.conn.Exec("PRAGMA foreign_key_check"); err != nil {
		t.Error(err)
	}
}

func TestVisits(t *testing.T) {
	f := setup(t)
	desk, auditor, super := f.login("resepsionis"), f.login("auditor"), f.login("super")
	for _, tc := range []struct {
		field, value string
	}{
		{"identity_number", "123"}, {"verified", "false"}, {"name", ""},
		{"category", "lain"}, {"birth_date", "2024-13-01"}, {"document_type", "paspor"}, {"photo", "<svg/>"}, {"photo", ""},
	} {
		res := f.checkIn(desk, map[string]string{tc.field: tc.value})
		if body := read(res); res.StatusCode != 422 || !strings.Contains(body, `"`+tc.field+`"`) {
			t.Errorf("%s=%q: %d %s", tc.field, tc.value, res.StatusCode, body)
		}
	}
	if got := f.checkIn(auditor, nil).StatusCode; got != 403 {
		t.Errorf("auditor check-in = %d", got)
	}
	first := fmt.Sprintf("PTW-%d-0001", time.Now().In(database.WIB).Year())
	if res := f.checkIn(desk, map[string]string{"work_permit_number": "PTW-PALSU"}); res.StatusCode != 201 || !strings.Contains(read(res), first) {
		t.Fatalf("check-in = %d", res.StatusCode)
	}
	if got := f.checkIn(desk, nil).StatusCode; got != 409 {
		t.Errorf("double check-in = %d", got)
	}
	if files, _ := os.ReadDir(f.cfg.PhotoDir()); len(files) != 1 {
		t.Errorf("photos on disk = %d", len(files))
	}

	list := read(f.send("POST", "/api/visits/search", `{"query":"3174051208920003","status":"checked_in"}`, auditor))
	if !strings.Contains(list, "317405******0003") || strings.Contains(list, "3174051208920003") {
		t.Errorf("list not masked: %s", list)
	}
	if empty := read(f.send("POST", "/api/visits/search", `{"query":"%"}`, auditor)); !strings.Contains(empty, `"total":0`) {
		t.Errorf("wildcard matched: %s", empty)
	}
	if detail := read(f.send("GET", "/api/visits/1", "", auditor)); !strings.Contains(detail, "3174051208920003") {
		t.Errorf("detail = %s", detail)
	}
	res := f.send("GET", "/api/visits/1/photo", "", auditor)
	if res.StatusCode != 200 || res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("Content-Type") != "image/png" {
		t.Errorf("photo = %d %v", res.StatusCode, res.Header)
	}
	f.expect(401, "GET", "/api/visits/1/photo", "", nil)
	f.expect(404, "GET", "/api/visits/9", "", auditor)

	csv := read(f.send("POST", "/api/visits/export", `{}`, super))
	if !strings.Contains(csv, "'=cmd()") || strings.Contains(csv, "3174051208920003") {
		t.Errorf("csv = %s", csv)
	}
	for _, tc := range []struct{ number, category, permit string }{
		{"3174051208920004", "data_center", strings.Replace(first, "0001", "0002", 1)},
		{"3174051208920005", "regular", `"work_permit_number":""`},
	} {
		body := read(f.checkIn(desk, map[string]string{"identity_number": tc.number, "category": tc.category}))
		if !strings.Contains(body, tc.permit) {
			t.Errorf("%s permit = %s", tc.category, body)
		}
	}
	f.expect(403, "POST", "/api/visits/1/checkout", "", auditor)
	f.expect(204, "POST", "/api/visits/1/checkout", "", desk)
	f.expect(409, "POST", "/api/visits/1/checkout", "", desk)
	f.expect(404, "POST", "/api/visits/9/checkout", "", desk)

	var dashboard struct {
		Today, Active int
		CheckedOut    int `json:"checked_out"`
		Trend         []struct {
			CheckIn  int `json:"check_in"`
			CheckOut int `json:"check_out"`
		}
	}
	for period, points := range map[string]int{"day": 24, "week": 7, "month": 30} {
		json.NewDecoder(f.send("GET", "/api/dashboard?period="+period, "", super).Body).Decode(&dashboard)
		in, out := 0, 0
		for _, p := range dashboard.Trend {
			in, out = in+p.CheckIn, out+p.CheckOut
		}
		if len(dashboard.Trend) != points || in != 3 || out != 1 || dashboard.Today != 3 || dashboard.Active != 2 || dashboard.CheckedOut != 1 {
			t.Errorf("%s: %+v", period, dashboard)
		}
	}
	logs := read(f.send("GET", "/api/audit?entity=visit", "", super))
	for _, action := range []string{"check_in", "check_out", "view", "view_photo", "export"} {
		if !strings.Contains(logs, `"`+action+`"`) {
			t.Errorf("audit misses %s", action)
		}
	}
}

package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"shortener/internal/auth"
	"shortener/internal/storage"
)

const base = "http://localhost:8080"

func newServer() http.Handler {
	return New(storage.NewMemory(), base).Router()
}

func do(h http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func userCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.CookieName {
			return c
		}
	}
	t.Fatal("cookie user_id was not set")
	return nil
}

func shorten(t *testing.T, h http.Handler, url string, c *http.Cookie) (*httptest.ResponseRecorder, string) {
	t.Helper()
	rec := do(h, http.MethodPost, "/api/shorten", `{"url":"`+url+`"}`, c)
	if rec.Code != http.StatusCreated {
		t.Fatalf("shorten status = %d, body %q", rec.Code, rec.Body.String())
	}
	var resp shortenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	return rec, resp.Result
}

func TestShortenAndRedirect(t *testing.T) {
	h := newServer()
	_, short := shorten(t, h, "https://example.com/long/path", nil)
	if !strings.HasPrefix(short, base+"/") {
		t.Fatalf("unexpected short url %q", short)
	}

	rec := do(h, http.MethodGet, strings.TrimPrefix(short, base), "", nil)
	if rec.Code != http.StatusTemporaryRedirect {
		t.Fatalf("status = %d", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "https://example.com/long/path" {
		t.Fatalf("Location = %q", loc)
	}
}

func TestRedirectNotFound(t *testing.T) {
	if rec := do(newServer(), http.MethodGet, "/unknown", "", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestShortenBadRequests(t *testing.T) {
	h := newServer()
	for _, body := range []string{``, `not json`, `{}`, `{"url":""}`, `{"url":"ftp://x"}`, `{"url":"example.com"}`} {
		if rec := do(h, http.MethodPost, "/api/shorten", body, nil); rec.Code != http.StatusBadRequest {
			t.Errorf("body %q: status = %d, want 400", body, rec.Code)
		}
	}
}

func TestNewUserGetsSignedCookie(t *testing.T) {
	rec, _ := shorten(t, newServer(), "https://example.com", nil)
	c := userCookie(t, rec)
	if _, err := auth.Decode(c.Value); err != nil {
		t.Fatalf("cookie must be valid: %v", err)
	}
}

func TestValidCookieIsReused(t *testing.T) {
	h := newServer()
	rec, _ := shorten(t, h, "https://example.com", nil)
	c := userCookie(t, rec)

	rec2, _ := shorten(t, h, "https://example.org", c)
	for _, c2 := range rec2.Result().Cookies() {
		if c2.Name == auth.CookieName {
			t.Fatal("valid cookie must not be re-issued")
		}
	}
}

func TestTamperedCookieRejected(t *testing.T) {
	h := newServer()
	rec, _ := shorten(t, h, "https://example.com", nil)
	c := userCookie(t, rec)

	bad := &http.Cookie{Name: auth.CookieName, Value: "other-user" + c.Value[strings.Index(c.Value, ":"):]}
	rec2 := do(h, http.MethodGet, "/api/user/urls", "", bad)
	if rec2.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec2.Code)
	}
	userCookie(t, rec2) // выдана новая cookie
}

func TestUserURLs(t *testing.T) {
	h := newServer()
	rec, short := shorten(t, h, "https://example.com/a", nil)
	c := userCookie(t, rec)

	list := do(h, http.MethodGet, "/api/user/urls", "", c)
	if list.Code != http.StatusOK {
		t.Fatalf("status = %d", list.Code)
	}
	var got []UserURL
	if err := json.Unmarshal(list.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ShortURL != short || got[0].OriginalURL != "https://example.com/a" {
		t.Fatalf("unexpected list: %+v", got)
	}
}

func TestUserURLsIsolatedBetweenUsers(t *testing.T) {
	h := newServer()
	shorten(t, h, "https://example.com/a", nil)
	rec, _ := shorten(t, h, "https://example.com/b", nil)
	c2 := userCookie(t, rec)

	var got []UserURL
	list := do(h, http.MethodGet, "/api/user/urls", "", c2)
	if err := json.Unmarshal(list.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].OriginalURL != "https://example.com/b" {
		t.Fatalf("user must see only own urls: %+v", got)
	}
}

func TestUserURLsNoContent(t *testing.T) {
	h := newServer()
	if rec := do(h, http.MethodGet, "/api/user/urls", "", nil); rec.Code != http.StatusNoContent {
		t.Fatalf("no cookie: status = %d, want 204", rec.Code)
	}

	id, _ := auth.NewUserID()
	c := &http.Cookie{Name: auth.CookieName, Value: auth.Encode(id)}
	if rec := do(h, http.MethodGet, "/api/user/urls", "", c); rec.Code != http.StatusNoContent {
		t.Fatalf("valid cookie without urls: status = %d, want 204", rec.Code)
	}
}

func TestUserURLsUnauthorized(t *testing.T) {
	h := newServer()
	for _, v := range []string{"", "no-colon", ":signature", "userid:"} {
		c := &http.Cookie{Name: auth.CookieName, Value: v}
		if rec := do(h, http.MethodGet, "/api/user/urls", "", c); rec.Code != http.StatusUnauthorized {
			t.Errorf("cookie %q: status = %d, want 401", v, rec.Code)
		}
	}
}

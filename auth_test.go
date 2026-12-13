package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestPreviewFormLogin(t *testing.T) {
	t.Setenv("PREVIEW_USER", "preview")
	t.Setenv("PREVIEW_PASSWORD", "preview")
	t.Setenv("PREVIEW_SESSION_KEY", strings.Repeat("ab", 32))
	t.Setenv("PREVIEW_REQUIRE_AUTH", "1")
	handler := newHandler()

	request := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		var reader *strings.Reader
		reader = strings.NewReader(body)
		req := httptest.NewRequest(method, path, reader)
		if body != "" {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		return response
	}
	start := request(http.MethodGet, "/preview/c?lang=es", "", nil)
	if start.Code != http.StatusSeeOther || !strings.Contains(start.Header().Get("Location"), "/login?next=") {
		t.Fatalf("unexpected redirect: %d %q", start.Code, start.Header().Get("Location"))
	}
	for _, path := range []string{"/", "/en/", "/css/style.css", "/js/main.js"} {
		if blocked := request(http.MethodGet, path, "", nil); blocked.Code != http.StatusSeeOther {
			t.Errorf("%s exposed without login: %d", path, blocked.Code)
		}
	}
	login := request(http.MethodGet, start.Header().Get("Location"), "", nil)
	if login.Code != http.StatusOK || !strings.Contains(login.Body.String(), "Vista privada") {
		t.Fatal("Spanish login page missing")
	}
	bad := request(http.MethodPost, "/login", url.Values{"user": {"preview"}, "password": {"wrong"}, "next": {"/preview/c?lang=es"}}.Encode(), nil)
	if bad.Code != http.StatusOK || !strings.Contains(bad.Body.String(), "Los datos no coinciden") {
		t.Fatal("login error missing")
	}
	success := request(http.MethodPost, "/login", url.Values{"user": {"preview"}, "password": {"preview"}, "next": {"/preview/c?lang=es"}}.Encode(), nil)
	if success.Code != http.StatusSeeOther || success.Header().Get("Location") != "/preview/c?lang=es" {
		t.Fatalf("login redirect: %d %q", success.Code, success.Header().Get("Location"))
	}
	cookies := success.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure {
		t.Fatal("secure session cookie missing")
	}
	home := request(http.MethodGet, "/", "", cookies[0])
	if home.Code != http.StatusOK || !strings.Contains(home.Body.String(), "Bar El Infierno") {
		t.Fatal("authenticated static design failed")
	}
	englishLogin := request(http.MethodPost, "/login", url.Values{"user": {"preview"}, "password": {"preview"}, "next": {"/en/"}}.Encode(), nil)
	if englishLogin.Code != http.StatusSeeOther || englishLogin.Header().Get("Location") != "/en/" {
		t.Fatalf("English login redirect: %d %q", englishLogin.Code, englishLogin.Header().Get("Location"))
	}
	page := request(http.MethodGet, "/preview/c?lang=es", "", cookies[0])
	if page.Code != http.StatusGone || !strings.Contains(page.Body.String(), "Design preview removed") {
		t.Fatal("authenticated preview failed")
	}
	photo := request(http.MethodGet, "/static/images/terrace.webp", "", cookies[0])
	if photo.Code != http.StatusOK {
		t.Fatal("authenticated photo failed")
	}
	blockedPhoto := request(http.MethodGet, "/static/images/terrace.webp", "", nil)
	if blockedPhoto.Code != http.StatusSeeOther {
		t.Fatal("photo exposed without login")
	}
}

func TestSafeNext(t *testing.T) {
	for _, next := range []string{"https://example.com/", "//example.com/", "/static/images/terrace.webp"} {
		if got := safeNext(next); got != "/" {
			t.Fatalf("unsafe next %q returned %q", next, got)
		}
	}
}

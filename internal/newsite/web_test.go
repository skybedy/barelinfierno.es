package newsite

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/crypto/argon2"
)

func TestEditableHeroKeepsLanguagesIndependent(t *testing.T) {
	app, err := Open(filepath.Join(t.TempDir(), "site.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		t.Fatal(err)
	}
	hash := argon2.IDKey([]byte("test-password-123"), salt, 1, 64*1024, 4, 32)
	encoded := "argon2id$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(hash)
	if _, err := app.db.Exec("INSERT INTO admin_users(username, password_hash) VALUES(?, ?)", "editor", encoded); err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()

	form := url.Values{"username": {"editor"}, "password": {"test-password-123"}}
	login := httptest.NewRequest(http.MethodPost, "/admin/login", strings.NewReader(form.Encode()))
	login.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, login)
	if result.Code != http.StatusSeeOther || len(result.Result().Cookies()) == 0 {
		t.Fatalf("login: status %d, cookies %d", result.Code, len(result.Result().Cookies()))
	}
	cookie := result.Result().Cookies()[0]

	es, err := app.Hero("es")
	if err != nil {
		t.Fatal(err)
	}
	originalEN, err := app.Hero("en")
	if err != nil {
		t.Fatal(err)
	}
	edit := url.Values{
		"csrf": {csrf(cookie.Value)}, "lang": {"es"}, "version": {strconv.Itoa(es.Version)},
		"eyebrow": {es.Eyebrow}, "title": {"NUEVO INFIERNO"}, "intro": {es.Intro},
		"primary_text": {es.PrimaryText}, "primary_url": {es.PrimaryURL},
		"secondary_text": {es.SecondaryText}, "secondary_url": {es.SecondaryURL},
		"seo_title": {es.SEOTitle}, "seo_description": {es.SEODescription},
	}
	request := httptest.NewRequest(http.MethodPost, "/admin/hero", strings.NewReader(edit.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	result = httptest.NewRecorder()
	handler.ServeHTTP(result, request)
	if result.Code != http.StatusSeeOther || !strings.Contains(result.Header().Get("Location"), "/admin/login") {
		t.Fatalf("unauthenticated edit status %d", result.Code)
	}

	request = httptest.NewRequest(http.MethodPost, "/admin/hero", strings.NewReader(edit.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(cookie)
	result = httptest.NewRecorder()
	handler.ServeHTTP(result, request)
	if result.Code != http.StatusSeeOther {
		t.Fatalf("authenticated edit status %d: %s", result.Code, result.Body.String())
	}
	updatedES, _ := app.Hero("es")
	updatedEN, _ := app.Hero("en")
	if updatedES.Title != "NUEVO INFIERNO" || updatedEN.Title != originalEN.Title {
		t.Fatalf("language content changed unexpectedly: es=%q, en=%q", updatedES.Title, updatedEN.Title)
	}

	edit.Set("version", strconv.Itoa(updatedES.Version))
	edit.Del("csrf")
	request = httptest.NewRequest(http.MethodPost, "/admin/hero", strings.NewReader(edit.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(cookie)
	result = httptest.NewRecorder()
	handler.ServeHTTP(result, request)
	if result.Code != http.StatusForbidden {
		t.Fatalf("missing CSRF token status %d", result.Code)
	}
}

func TestSectionVisibilityAndTranslations(t *testing.T) {
	app, err := Open(filepath.Join(t.TempDir(), "site.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	es, err := app.Section("story", "es")
	if err != nil {
		t.Fatal(err)
	}
	en, err := app.Section("story", "en")
	if err != nil {
		t.Fatal(err)
	}
	es.Title = "Historia del bar"
	es.Visible = false
	if err := app.SaveSection(es); err != nil {
		t.Fatal(err)
	}
	if err := app.SaveSection(es); err == nil {
		t.Fatal("stale edit unexpectedly succeeded")
	}
	updatedES, _ := app.Section("story", "es")
	updatedEN, _ := app.Section("story", "en")
	if updatedES.Title != "Historia del bar" || updatedEN.Title != en.Title || updatedEN.Visible {
		t.Fatalf("unexpected section state: es=%+v en=%+v", updatedES, updatedEN)
	}
	visible, err := app.Sections("es", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range visible {
		if s.Code == "story" {
			t.Fatal("hidden section appeared in public list")
		}
	}
}

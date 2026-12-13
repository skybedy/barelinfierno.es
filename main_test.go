package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPreviewRoutes(t *testing.T) {
	h := newHandler()
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/", nil))
	if r.Code != http.StatusOK {
		t.Fatalf("status %d: %s", r.Code, r.Body.String())
	}
	if r.Header().Get("X-Robots-Tag") != "noindex, nofollow" {
		t.Fatal("preview must stay unindexed")
	}
	for _, want := range []string{"Bar El Infierno", `<html lang="es"`, "./css/style.css", "./js/main.js"} {
		if !strings.Contains(r.Body.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(r.Body.String(), "images.myguide-cdn.com") {
		t.Error("remote image URL found")
	}

	cases := []struct {
		path        string
		contentType string
		content     string
	}{
		{"/css/style.css", "text/css", ".neon-text-red"},
		{"/js/main.js", "javascript", "createSmokeEffect"},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			r := httptest.NewRecorder()
			h.ServeHTTP(r, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if r.Code != http.StatusOK {
				t.Fatalf("status %d: %s", r.Code, r.Body.String())
			}
			if got := r.Header().Get("Content-Type"); !strings.Contains(got, tc.contentType) {
				t.Errorf("unexpected MIME type %q", got)
			}
			if !strings.Contains(r.Body.String(), tc.content) {
				t.Errorf("missing %q", tc.content)
			}
		})
	}
}
func TestStaticPhoto(t *testing.T) {
	r := httptest.NewRecorder()
	newHandler().ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/static/images/terrace.webp", nil))
	if r.Code != http.StatusOK {
		t.Fatalf("status %d", r.Code)
	}
	if r.Header().Get("Content-Type") != "image/webp" {
		t.Fatalf("content type: %s", r.Header().Get("Content-Type"))
	}
	if r.Body.Len() < 10000 {
		t.Fatal("photo unexpectedly small")
	}
}

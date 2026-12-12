package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPreviewRoutes(t *testing.T) {
	h := newHandler()
	cases := []struct {
		path string
		want []string
	}{
		{"/", []string{"Three ways into", "/preview/a", "/preview/b", "/preview/c"}},
		{"/preview/a", []string{"A different kind of night.", "/static/images/steampunk.webp", "lang=es"}},
		{"/preview/a?lang=es", []string{"Una noche diferente.", "Cócteles", "lang=en"}},
		{"/preview/b", []string{"A different kind of night.", "DRINKS", "/static/images/terrace.webp"}},
		{"/preview/b?lang=es", []string{"Una noche diferente.", "CON CARÁCTER.", "lang=en"}},
		{"/preview/c", []string{"A different kind of night.", "c-page", "lang=es"}},
		{"/preview/c?lang=es", []string{"Una noche diferente.", "c-page", "lang=en"}},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			r := httptest.NewRecorder()
			h.ServeHTTP(r, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if r.Code != http.StatusOK {
				t.Fatalf("status %d: %s", r.Code, r.Body.String())
			}
			if r.Header().Get("X-Robots-Tag") != "noindex, nofollow" {
				t.Fatal("preview must stay unindexed")
			}
			for _, want := range tc.want {
				if !strings.Contains(r.Body.String(), want) {
					t.Errorf("missing %q", want)
				}
			}
			if strings.Contains(r.Body.String(), "images.myguide-cdn.com") {
				t.Error("remote image URL found")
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

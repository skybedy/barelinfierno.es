package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const previewCookie = "el_infierno_preview"
const previewSessionLength = 24 * time.Hour

type loginPage struct {
	Content Content
	Next    string
	Error   bool
}

type previewAuth struct {
	user     string
	password string
	key      []byte
	contents map[string]Content
	template *template.Template
}

func previewGate(next http.Handler, contents map[string]Content, loginTemplate *template.Template) http.Handler {
	password := os.Getenv("PREVIEW_PASSWORD")
	if password == "" {
		if os.Getenv("PREVIEW_REQUIRE_AUTH") == "1" {
			log.Fatal("PREVIEW_PASSWORD is required for this deployment")
		}
		return next
	}
	key, err := hex.DecodeString(os.Getenv("PREVIEW_SESSION_KEY"))
	if err != nil || len(key) < 32 {
		log.Fatal("PREVIEW_SESSION_KEY must be at least 32 random bytes in hex")
	}
	user := os.Getenv("PREVIEW_USER")
	if user == "" {
		user = "preview"
	}
	auth := previewAuth{user: user, password: password, key: key, contents: contents, template: loginTemplate}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/static/css/site.css" {
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/login" {
			auth.login(w, r)
			return
		}
		if auth.validSession(r) {
			next.ServeHTTP(w, r)
			return
		}
		http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
	})
}

func (a previewAuth) login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	next := safeNext(r.URL.Query().Get("next"))
	if r.Method == http.MethodPost {
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form", http.StatusBadRequest)
			return
		}
		next = safeNext(r.PostForm.Get("next"))
		submittedUser := sha256.Sum256([]byte(r.PostForm.Get("user")))
		expectedUser := sha256.Sum256([]byte(a.user))
		submittedPassword := sha256.Sum256([]byte(r.PostForm.Get("password")))
		expectedPassword := sha256.Sum256([]byte(a.password))
		if subtle.ConstantTimeCompare(submittedUser[:], expectedUser[:]) == 1 && subtle.ConstantTimeCompare(submittedPassword[:], expectedPassword[:]) == 1 {
			expires := time.Now().Add(previewSessionLength).Unix()
			message := strconv.FormatInt(expires, 10)
			mac := hmac.New(sha256.New, a.key)
			_, _ = mac.Write([]byte(message))
			value := message + "." + hex.EncodeToString(mac.Sum(nil))
			http.SetCookie(w, &http.Cookie{Name: previewCookie, Value: value, Path: "/", MaxAge: int(previewSessionLength.Seconds()), HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
			http.Redirect(w, r, next, http.StatusSeeOther)
			return
		}
		a.renderLogin(w, next, true)
		return
	}
	if a.validSession(r) {
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}
	a.renderLogin(w, next, false)
}

func (a previewAuth) renderLogin(w http.ResponseWriter, next string, showError bool) {
	language := "en"
	if parsed, err := url.Parse(next); err == nil {
		lang := parsed.Query().Get("lang")
		if parsed.Path == "/" && lang != "en" || parsed.Path != "/en/" && lang == "es" {
			language = "es"
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := a.template.Execute(w, loginPage{Content: a.contents[language], Next: next, Error: showError}); err != nil {
		log.Print(err)
	}
}

func (a previewAuth) validSession(r *http.Request) bool {
	cookie, err := r.Cookie(previewCookie)
	if err != nil {
		return false
	}
	timestamp, signature, ok := strings.Cut(cookie.Value, ".")
	if !ok {
		return false
	}
	expires, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || expires <= time.Now().Unix() || expires > time.Now().Add(previewSessionLength).Unix() {
		return false
	}
	provided, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, a.key)
	_, _ = fmt.Fprint(mac, timestamp)
	return hmac.Equal(provided, mac.Sum(nil))
}

func safeNext(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.IsAbs() || parsed.Host != "" || parsed.Fragment != "" {
		return "/"
	}
	switch parsed.Path {
	case "/en":
		parsed.Path = "/en/"
		return parsed.RequestURI()
	case "/", "/en/", "/preview/a", "/preview/b", "/preview/c":
		return parsed.RequestURI()
	}
	return "/"
}

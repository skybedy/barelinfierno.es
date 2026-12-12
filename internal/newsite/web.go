package newsite

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
)

//go:embed templates/*.html static/*
var assets embed.FS

type pageData struct {
	Hero     Hero
	Sections []Section
	Section  Section
	OtherURL string
	HomeURL  string
	AdminURL string
	CSRF     string
	Error    string
	Saved    bool
	Login    bool
}

func (a *App) Handler() http.Handler {
	public := template.Must(template.ParseFS(assets, "templates/public.html"))
	editor := template.Must(template.ParseFS(assets, "templates/editor.html"))
	sectionEditor := template.Must(template.ParseFS(assets, "templates/section-editor.html"))
	login := template.Must(template.ParseFS(assets, "templates/admin-login.html"))
	mux := http.NewServeMux()

	mux.HandleFunc("GET /static/site.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		raw, _ := assets.ReadFile("static/site.css")
		_, _ = w.Write(raw)
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		a.publicPage(w, "es", public)
	})
	mux.HandleFunc("GET /en/", func(w http.ResponseWriter, r *http.Request) {
		a.publicPage(w, "en", public)
	})
	mux.HandleFunc("GET /admin/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		if a.loggedIn(r) {
			http.Redirect(w, r, "/admin/", http.StatusSeeOther)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = login.Execute(w, pageData{})
	})
	mux.HandleFunc("POST /admin/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !sameOrigin(r) {
			http.Error(w, "Invalid origin", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form", http.StatusBadRequest)
			return
		}
		id, ok := a.authenticate(r.PostForm.Get("username"), r.PostForm.Get("password"))
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			_ = login.Execute(w, pageData{Error: "Nesprávné přihlašovací údaje."})
			return
		}
		token, err := a.newSession(id)
		if err != nil {
			http.Error(w, "Cannot start session", http.StatusInternalServerError)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "elinfierno_admin", Value: token, Path: "/admin", HttpOnly: true, Secure: secureCookie(r), SameSite: http.SameSiteStrictMode, MaxAge: 12 * 60 * 60})
		http.Redirect(w, r, "/admin/", http.StatusSeeOther)
	})
	mux.HandleFunc("POST /admin/logout", func(w http.ResponseWriter, r *http.Request) {
		if !a.requireAdmin(w, r) {
			return
		}
		if !checkCSRF(w, r) {
			http.Error(w, "Invalid form token", http.StatusForbidden)
			return
		}
		c, _ := r.Cookie("elinfierno_admin")
		_ = a.deleteSession(c.Value)
		http.SetCookie(w, &http.Cookie{Name: c.Name, Path: "/admin", MaxAge: -1, HttpOnly: true, Secure: secureCookie(r), SameSite: http.SameSiteStrictMode})
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /admin/", func(w http.ResponseWriter, r *http.Request) {
		if !a.requireAdmin(w, r) {
			return
		}
		lang := r.URL.Query().Get("lang")
		if lang != "en" {
			lang = "es"
		}
		h, err := a.Hero(lang)
		if err != nil {
			http.Error(w, "Cannot read content", http.StatusInternalServerError)
			return
		}
		a.editorPage(w, r, editor, h, "", r.URL.Query().Get("saved") == "1", http.StatusOK)
	})
	mux.HandleFunc("POST /admin/hero", func(w http.ResponseWriter, r *http.Request) {
		if !a.requireAdmin(w, r) {
			return
		}
		if !checkCSRF(w, r) {
			http.Error(w, "Invalid form token", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 32*1024)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form", http.StatusBadRequest)
			return
		}
		version, err := strconv.Atoi(r.PostForm.Get("version"))
		if err != nil {
			http.Error(w, "Invalid version", http.StatusBadRequest)
			return
		}
		h := Hero{
			Lang: r.PostForm.Get("lang"), Eyebrow: r.PostForm.Get("eyebrow"),
			Title: r.PostForm.Get("title"), Intro: r.PostForm.Get("intro"),
			PrimaryText: r.PostForm.Get("primary_text"), PrimaryURL: r.PostForm.Get("primary_url"),
			SecondaryText: r.PostForm.Get("secondary_text"), SecondaryURL: r.PostForm.Get("secondary_url"),
			SEOTitle: r.PostForm.Get("seo_title"), SEODescription: r.PostForm.Get("seo_description"),
			Version: version,
		}
		if err := a.SaveHero(h); err != nil {
			a.editorPage(w, r, editor, h, err.Error(), false, http.StatusBadRequest)
			return
		}
		http.Redirect(w, r, "/admin/?lang="+h.Lang+"&saved=1", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /admin/section/{code}", func(w http.ResponseWriter, r *http.Request) {
		if !a.requireAdmin(w, r) {
			return
		}
		lang := r.URL.Query().Get("lang")
		if lang != "en" {
			lang = "es"
		}
		s, err := a.Section(r.PathValue("code"), lang)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		a.sectionEditorPage(w, r, sectionEditor, s, "", r.URL.Query().Get("saved") == "1", http.StatusOK)
	})
	mux.HandleFunc("POST /admin/section/{code}", func(w http.ResponseWriter, r *http.Request) {
		if !a.requireAdmin(w, r) {
			return
		}
		if !checkCSRF(w, r) {
			http.Error(w, "Invalid form token", http.StatusForbidden)
			return
		}
		version, err := strconv.Atoi(r.PostForm.Get("version"))
		if err != nil {
			http.Error(w, "Invalid version", http.StatusBadRequest)
			return
		}
		s := Section{
			Code: r.PathValue("code"), Lang: r.PostForm.Get("lang"),
			Eyebrow: r.PostForm.Get("eyebrow"), Title: r.PostForm.Get("title"),
			Body: r.PostForm.Get("body"), Visible: r.PostForm.Get("visible") == "1",
			Version: version,
		}
		if err := a.SaveSection(s); err != nil {
			a.sectionEditorPage(w, r, sectionEditor, s, err.Error(), false, http.StatusBadRequest)
			return
		}
		http.Redirect(w, r, "/admin/section/"+s.Code+"?lang="+s.Lang+"&saved=1", http.StatusSeeOther)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self'; style-src 'self'; script-src 'self'; base-uri 'self'; object-src 'none'; form-action 'self'")
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		mux.ServeHTTP(w, r)
	})
}

func (a *App) publicPage(w http.ResponseWriter, lang string, tmpl *template.Template) {
	h, err := a.Hero(lang)
	if err != nil {
		http.Error(w, "Cannot read content", http.StatusInternalServerError)
		return
	}
	sections, err := a.Sections(lang, false)
	if err != nil {
		http.Error(w, "Cannot read content", http.StatusInternalServerError)
		return
	}
	other := "/en/"
	home := "/"
	if lang == "en" {
		other = "/"
		home = "/en/"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, pageData{Hero: h, Sections: sections, OtherURL: other, HomeURL: home}); err != nil {
		log.Print(err)
	}
}

func (a *App) editorPage(w http.ResponseWriter, r *http.Request, tmpl *template.Template, h Hero, message string, saved bool, code int) {
	c, _ := r.Cookie("elinfierno_admin")
	other := "en"
	if h.Lang == "en" {
		other = "es"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	sections, err := a.Sections(h.Lang, true)
	if err != nil {
		http.Error(w, "Cannot read sections", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(code)
	if err := tmpl.Execute(w, pageData{Hero: h, Sections: sections, OtherURL: "/admin/?lang=" + other, HomeURL: "/", CSRF: csrf(c.Value), Error: message, Saved: saved}); err != nil {
		log.Print(err)
	}
}

func (a *App) sectionEditorPage(w http.ResponseWriter, r *http.Request, tmpl *template.Template, s Section, message string, saved bool, code int) {
	c, _ := r.Cookie("elinfierno_admin")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	if err := tmpl.Execute(w, pageData{Section: s, CSRF: csrf(c.Value), Error: message, Saved: saved}); err != nil {
		log.Print(err)
	}
}

func (a *App) loggedIn(r *http.Request) bool {
	c, err := r.Cookie("elinfierno_admin")
	return err == nil && a.session(c.Value)
}

func (a *App) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	if a.loggedIn(r) {
		return true
	}
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
	return false
}

func csrf(token string) string {
	h := sha256.Sum256([]byte("csrf:" + token))
	return hex.EncodeToString(h[:])
}

func checkCSRF(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 32*1024)
	if err := r.ParseForm(); err != nil {
		return false
	}
	c, err := r.Cookie("elinfierno_admin")
	if err != nil || !sameOrigin(r) {
		return false
	}
	return subtleEqual([]byte(r.PostForm.Get("csrf")), []byte(csrf(c.Value)))
}

func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	return origin == "http://"+r.Host || origin == "https://"+r.Host
}

func secureCookie(r *http.Request) bool {
	return r.TLS != nil || os.Getenv("APP_HTTPS") == "1"
}

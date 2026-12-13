package main

import (
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/json"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

//go:embed index.html en/index.html css/style.css js/main.js templates/login.html content/*.json static/css/* static/images/*
var files embed.FS

type Drink struct {
	Name string `json:"name"`
	Note string `json:"note"`
}
type Category struct {
	Title  string  `json:"title"`
	Intro  string  `json:"intro"`
	Drinks []Drink `json:"drinks"`
}
type Photo struct {
	URL   string `json:"url"`
	Alt   string `json:"alt"`
	Label string `json:"label"`
}
type Content struct {
	Lang            string     `json:"lang"`
	SwitchLabel     string     `json:"switchLabel"`
	Nav             []string   `json:"nav"`
	Eyebrow         string     `json:"eyebrow"`
	HeroTitle       string     `json:"heroTitle"`
	HeroIntro       string     `json:"heroIntro"`
	Explore         string     `json:"explore"`
	Directions      string     `json:"directions"`
	DrinksLabel     string     `json:"drinksLabel"`
	DrinksIntro     string     `json:"drinksIntro"`
	MenuCaveat      string     `json:"menuCaveat"`
	Categories      []Category `json:"categories"`
	AboutLabel      string     `json:"aboutLabel"`
	AboutTitle      string     `json:"aboutTitle"`
	AboutText       string     `json:"aboutText"`
	GalleryLabel    string     `json:"galleryLabel"`
	GalleryIntro    string     `json:"galleryIntro"`
	Photos          []Photo    `json:"photos"`
	ContactLabel    string     `json:"contactLabel"`
	VisitTitle      string     `json:"visitTitle"`
	AddressLabel    string     `json:"addressLabel"`
	HoursLabel      string     `json:"hoursLabel"`
	Hours           string     `json:"hours"`
	HoursNote       string     `json:"hoursNote"`
	EmailLabel      string     `json:"emailLabel"`
	SocialLabel     string     `json:"socialLabel"`
	Close           string     `json:"close"`
	Footer          string     `json:"footer"`
	PreviewNote     string     `json:"previewNote"`
	Skip            string     `json:"skip"`
	MenuOpen        string     `json:"menuOpen"`
	Enlarge         string     `json:"enlarge"`
	Compare         string     `json:"compare"`
	SteampunkAlt    string     `json:"steampunkAlt"`
	DrinkCaption    string     `json:"drinkCaption"`
	Scroll          string     `json:"scroll"`
	BOpen           string     `json:"bOpen"`
	BTicker         string     `json:"bTicker"`
	BFruit          string     `json:"bFruit"`
	BDrinksHeading  string     `json:"bDrinksHeading"`
	BDrinksAccent   string     `json:"bDrinksAccent"`
	BAboutHeading   string     `json:"bAboutHeading"`
	BAboutAccent    string     `json:"bAboutAccent"`
	BGalleryHeading string     `json:"bGalleryHeading"`
	BGalleryAccent  string     `json:"bGalleryAccent"`
	BContactHeading string     `json:"bContactHeading"`
	BContactAccent  string     `json:"bContactAccent"`
	NavLabel        string     `json:"navLabel"`
	HomeLabel       string     `json:"homeLabel"`
	Facets          string     `json:"facets"`
	BrandSubtitle   string     `json:"brandSubtitle"`
	Expanded        string     `json:"expanded"`
	CHero1          string     `json:"cHero1"`
	CHero2          string     `json:"cHero2"`
	CHero3          string     `json:"cHero3"`
	CTerrace        string     `json:"cTerrace"`
	CDetails        string     `json:"cDetails"`
	CTopTag         string     `json:"cTopTag"`
	LoginTitle      string     `json:"loginTitle"`
	LoginIntro      string     `json:"loginIntro"`
	LoginUser       string     `json:"loginUser"`
	LoginPassword   string     `json:"loginPassword"`
	LoginSubmit     string     `json:"loginSubmit"`
	LoginError      string     `json:"loginError"`
	LoginNote       string     `json:"loginNote"`
}
type Page struct {
	Content     Content
	OtherLang   string
	Path        string
	Canonical   string
	Title       string
	Description string
}

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := &http.Server{Addr: addr, Handler: newHandler(), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("El Infierno preview listening on http://%s", addr)
	log.Fatal(server.ListenAndServe())
}

func newHandler() http.Handler {
	contents := map[string]Content{}
	for _, lang := range []string{"en", "es"} {
		raw, err := files.ReadFile("content/" + lang + ".json")
		if err != nil {
			log.Fatal(err)
		}
		var c Content
		if err := json.Unmarshal(raw, &c); err != nil {
			log.Fatal(err)
		}
		contents[lang] = c
	}
	loginTemplate, err := template.ParseFS(files, "templates/login.html")
	if err != nil {
		log.Fatal(err)
	}
	staticFS, err := fs.Sub(files, "static")
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))
	mux.HandleFunc("GET /{$}", designPage("index.html"))
	mux.HandleFunc("GET /en/{$}", designPage("en/index.html"))
	for _, asset := range []string{"css/style.css", "js/main.js"} {
		mux.HandleFunc("GET /"+asset, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, files, asset)
		})
	}
	mux.HandleFunc("GET /preview/{variant}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		http.Error(w, "Design preview removed", http.StatusGone)
	})

	return securityHeaders(previewGate(mux, contents, loginTemplate))
}

func designPage(path string) http.HandlerFunc {
	rawPage, err := files.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	page := string(rawPage)
	// The standalone HTML has one inline script, the Tailwind configuration.
	_, afterScriptTag, open := strings.Cut(page, "<script>")
	config, _, close := strings.Cut(afterScriptTag, "</script>")
	if !open || !close {
		log.Fatalf("missing inline Tailwind configuration in %s", path)
	}
	configHash := sha256.Sum256([]byte(config))
	designPolicy := strings.Join([]string{
		"default-src 'self'",
		"script-src 'self' https://cdn.tailwindcss.com 'sha256-" + base64.StdEncoding.EncodeToString(configHash[:]) + "'",
		"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com https://cdnjs.cloudflare.com",
		"font-src 'self' https://fonts.gstatic.com https://cdnjs.cloudflare.com",
		"base-uri 'self'",
		"object-src 'none'",
	}, "; ")
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		w.Header().Set("Content-Security-Policy", designPolicy)
		http.ServeContent(w, r, "index.html", time.Time{}, strings.NewReader(page))
	}
}
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", strings.Join([]string{"default-src 'self'", "img-src 'self'", "style-src 'self'", "script-src 'self'", "base-uri 'self'", "object-src 'none'"}, "; "))
		next.ServeHTTP(w, r)
	})
}

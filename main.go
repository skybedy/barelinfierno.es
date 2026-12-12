package main

import (
	"embed"
	"encoding/json"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

//go:embed templates/*.html content/*.json static/css/* static/js/* static/images/*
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
	templates := map[string]*template.Template{}
	for _, variant := range []string{"a", "b", "c", "index", "login"} {
		t, err := template.ParseFS(files, "templates/"+variant+".html")
		if err != nil {
			log.Fatal(err)
		}
		templates[variant] = t
	}
	staticFS, err := fs.Sub(files, "static")
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := templates["index"].Execute(w, nil); err != nil {
			log.Print(err)
		}
	})
	for _, variant := range []string{"a", "b", "c"} {
		v := variant
		mux.HandleFunc("GET /preview/"+v, func(w http.ResponseWriter, r *http.Request) {
			lang := r.URL.Query().Get("lang")
			if lang != "es" {
				lang = "en"
			}
			other := "es"
			if lang == "es" {
				other = "en"
			}
			c := contents[lang]
			p := Page{Content: c, OtherLang: other, Path: "/preview/" + v, Canonical: "https://barelinfierno.es/preview/" + v, Title: "Bar El Infierno | Cocktails in Los Cristianos", Description: "Horror, steampunk and creative cocktails in Los Cristianos, Tenerife."}
			if lang == "es" {
				p.Title = "Bar El Infierno | Cócteles en Los Cristianos"
				p.Description = "Terror, steampunk y cócteles creativos en Los Cristianos, Tenerife."
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("X-Robots-Tag", "noindex, nofollow")
			if err := templates[v].Execute(w, p); err != nil {
				log.Print(err)
			}
		})
	}
	return securityHeaders(previewGate(mux, contents, templates["login"]))
}
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", strings.Join([]string{"default-src 'self'", "img-src 'self'", "style-src 'self'", "script-src 'self'", "base-uri 'self'", "object-src 'none'"}, "; "))
		next.ServeHTTP(w, r)
	})
}

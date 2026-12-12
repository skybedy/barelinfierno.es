package newsite

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
	"golang.org/x/term"
	_ "modernc.org/sqlite"
)

type App struct {
	db *sql.DB
}

type Hero struct {
	Lang           string
	Eyebrow        string
	Title          string
	Intro          string
	PrimaryText    string
	PrimaryURL     string
	SecondaryText  string
	SecondaryURL   string
	SEOTitle       string
	SEODescription string
	Version        int
}

type Section struct {
	Code     string
	Lang     string
	Eyebrow  string
	Title    string
	Body     string
	Visible  bool
	Version  int
	Features []Feature
}

const schema = `
PRAGMA foreign_keys = ON;
CREATE TABLE IF NOT EXISTS admin_users (
  id INTEGER PRIMARY KEY,
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS admin_sessions (
  token_hash BLOB PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES admin_users(id) ON DELETE CASCADE,
  expires_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS hero_translations (
  lang TEXT PRIMARY KEY CHECK (lang IN ('es', 'en')),
  eyebrow TEXT NOT NULL,
  title TEXT NOT NULL,
  intro TEXT NOT NULL,
  primary_text TEXT NOT NULL,
  primary_url TEXT NOT NULL,
  secondary_text TEXT NOT NULL,
  secondary_url TEXT NOT NULL,
  seo_title TEXT NOT NULL,
  seo_description TEXT NOT NULL,
  version INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS sections (
  code TEXT PRIMARY KEY,
  position INTEGER NOT NULL,
  visible INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS section_translations (
  code TEXT NOT NULL REFERENCES sections(code) ON DELETE CASCADE,
  lang TEXT NOT NULL CHECK(lang IN ('es', 'en')),
  eyebrow TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL,
  body TEXT NOT NULL DEFAULT '',
  version INTEGER NOT NULL DEFAULT 1,
  PRIMARY KEY(code, lang)
);
CREATE TABLE IF NOT EXISTS menu_categories (
  id INTEGER PRIMARY KEY,
  position INTEGER NOT NULL,
  visible INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS menu_category_translations (
  category_id INTEGER NOT NULL REFERENCES menu_categories(id) ON DELETE CASCADE,
  lang TEXT NOT NULL CHECK(lang IN ('es', 'en')),
  name TEXT NOT NULL,
  PRIMARY KEY(category_id, lang)
);
CREATE TABLE IF NOT EXISTS menu_items (
  id INTEGER PRIMARY KEY,
  category_id INTEGER NOT NULL REFERENCES menu_categories(id),
  position INTEGER NOT NULL DEFAULT 0,
  price_cents INTEGER CHECK(price_cents IS NULL OR price_cents >= 0),
  visible INTEGER NOT NULL DEFAULT 1,
  version INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS menu_item_translations (
  item_id INTEGER NOT NULL REFERENCES menu_items(id) ON DELETE CASCADE,
  lang TEXT NOT NULL CHECK(lang IN ('es', 'en')),
  name TEXT NOT NULL DEFAULT '',
  description TEXT NOT NULL DEFAULT '',
  PRIMARY KEY(item_id, lang)
);
CREATE TABLE IF NOT EXISTS site_settings (
  id INTEGER PRIMARY KEY CHECK(id=1),
  address TEXT NOT NULL DEFAULT '',
  phone TEXT NOT NULL DEFAULT '',
  email TEXT NOT NULL DEFAULT '',
  map_url TEXT NOT NULL DEFAULT '',
  instagram_url TEXT NOT NULL DEFAULT '',
  tiktok_url TEXT NOT NULL DEFAULT ''
);
INSERT OR IGNORE INTO site_settings(id, address) VALUES(1, 'Los Cristianos, Tenerife');
CREATE TABLE IF NOT EXISTS opening_hours (
  weekday INTEGER PRIMARY KEY CHECK(weekday BETWEEN 1 AND 7),
  opens TEXT NOT NULL DEFAULT '',
  closes TEXT NOT NULL DEFAULT '',
  closed INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS section_features (
  id INTEGER PRIMARY KEY,
  section_code TEXT NOT NULL REFERENCES sections(code),
  position INTEGER NOT NULL,
  visible INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS section_feature_translations (
  feature_id INTEGER NOT NULL REFERENCES section_features(id) ON DELETE CASCADE,
  lang TEXT NOT NULL CHECK(lang IN ('es', 'en')),
  title TEXT NOT NULL,
  body TEXT NOT NULL DEFAULT '',
  PRIMARY KEY(feature_id, lang)
);
`

func Open(path string) (*App, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	seed := []Hero{
		{Lang: "es", Eyebrow: "HORROR · STEAMPUNK · CÓCTELES", Title: "EL INFIERNO", Intro: "Cruza la puerta y entra en otra noche. Cócteles de colores, figuras del terror y detalles steampunk se encuentran en Los Cristianos.", PrimaryText: "Explorar la carta", PrimaryURL: "#menu", SecondaryText: "Conoce el bar", SecondaryURL: "#story", SEOTitle: "Bar El Infierno | Cócteles en Los Cristianos", SEODescription: "Cócteles y una atmósfera de terror y steampunk en Los Cristianos, Tenerife."},
		{Lang: "en", Eyebrow: "HORROR · STEAMPUNK · COCKTAILS", Title: "EL INFIERNO", Intro: "Step through the door into a different night. Colourful cocktails, horror figures and steampunk details meet in Los Cristianos.", PrimaryText: "Explore the drinks", PrimaryURL: "#menu", SecondaryText: "Discover the bar", SecondaryURL: "#story", SEOTitle: "Bar El Infierno | Cocktails in Los Cristianos", SEODescription: "Cocktails and a horror and steampunk atmosphere in Los Cristianos, Tenerife."},
	}
	for _, h := range seed {
		_, err := db.Exec(`INSERT OR IGNORE INTO hero_translations
			(lang, eyebrow, title, intro, primary_text, primary_url, secondary_text, secondary_url, seo_title, seo_description)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			h.Lang, h.Eyebrow, h.Title, h.Intro, h.PrimaryText, h.PrimaryURL, h.SecondaryText, h.SecondaryURL, h.SEOTitle, h.SEODescription)
		if err != nil {
			db.Close()
			return nil, err
		}
	}
	for _, update := range []struct {
		lang, oldIntro string
		content        Hero
	}{
		{"es", "Una noche diferente en el corazón de Los Cristianos.", seed[0]},
		{"en", "A different night in the heart of Los Cristianos.", seed[1]},
	} {
		if _, err := db.Exec(`UPDATE hero_translations SET eyebrow=?, intro=?, primary_text=?, secondary_text=?, secondary_url=?, seo_title=?, seo_description=?
			WHERE lang=? AND intro=? AND version=1`,
			update.content.Eyebrow, update.content.Intro, update.content.PrimaryText, update.content.SecondaryText,
			update.content.SecondaryURL, update.content.SEOTitle, update.content.SEODescription, update.lang, update.oldIntro); err != nil {
			db.Close()
			return nil, err
		}
	}
	type sectionSeed struct {
		code, esEyebrow, esTitle, esBody, enEyebrow, enTitle, enBody string
	}
	sections := []sectionSeed{
		{"story", "DONDE EMPIEZA LA NOCHE", "Cada rincón cuenta una historia", "Entre figuras del cine de terror, engranajes y luces de colores, El Infierno invita a quedarse. Del primer cóctel a la última conversación, la atmósfera forma parte de la experiencia.", "WHERE THE NIGHT BEGINS", "Every corner tells a story", "Horror film figures, mechanical details and coloured light set the scene at El Infierno. From the first cocktail to the last conversation, the atmosphere is part of the experience."},
		{"menu", "LA CARTA", "Cócteles con carácter", "Una selección de nombres publicados por el bar. Consulta la carta completa, los ingredientes y los precios actuales con el equipo.", "THE MENU", "Cocktails with character", "A selection of names published by the bar. Ask the team for the full menu, ingredients and current prices."},
		{"gallery", "EL AMBIENTE", "El Infierno por dentro", "La terraza, los detalles steampunk, las figuras de terror y los cócteles dan forma a una noche diferente.", "THE ATMOSPHERE", "Step inside El Infierno", "The terrace, steampunk details, horror figures and cocktails shape a different kind of night."},
		{"events", "EN EL BAR", "La noche sigue", "Las próximas novedades del bar aparecerán aquí.", "AT THE BAR", "The night goes on", "Upcoming news from the bar will appear here."},
		{"visit", "VEN A VERNOS", "Encuentra El Infierno", "", "VISIT US", "Find El Infierno", ""},
	}
	for position, s := range sections {
		if _, err := db.Exec("INSERT OR IGNORE INTO sections(code, position) VALUES(?, ?)", s.code, position); err != nil {
			db.Close()
			return nil, err
		}
		for _, x := range []struct{ lang, eyebrow, title, body string }{
			{"es", s.esEyebrow, s.esTitle, s.esBody},
			{"en", s.enEyebrow, s.enTitle, s.enBody},
		} {
			if _, err := db.Exec("INSERT OR IGNORE INTO section_translations(code, lang, eyebrow, title, body) VALUES(?, ?, ?, ?, ?)", s.code, x.lang, x.eyebrow, x.title, x.body); err != nil {
				db.Close()
				return nil, err
			}
		}
	}
	oldSectionTitles := map[string][2]string{
		"story":   {"Una noche en El Infierno", "A night at El Infierno"},
		"menu":    {"Bebidas para la noche", "Drinks for the night"},
		"gallery": {"Entre sombras y luces", "Between shadow and light"},
		"events":  {"Próximos eventos", "Upcoming events"},
	}
	for _, s := range sections {
		old, changed := oldSectionTitles[s.code]
		if !changed {
			continue
		}
		for i, content := range []struct{ lang, eyebrow, title, body string }{
			{"es", s.esEyebrow, s.esTitle, s.esBody},
			{"en", s.enEyebrow, s.enTitle, s.enBody},
		} {
			if _, err := db.Exec(`UPDATE section_translations SET eyebrow=?, title=?, body=?
				WHERE code=? AND lang=? AND title=? AND version=1`,
				content.eyebrow, content.title, content.body, s.code, content.lang, old[i]); err != nil {
				db.Close()
				return nil, err
			}
		}
	}
	for _, category := range []struct {
		id int
		es string
		en string
	}{
		{1, "Especialidades de la casa", "House highlights"},
		{2, "Cócteles favoritos", "Cocktail favourites"},
	} {
		if _, err := db.Exec("INSERT OR IGNORE INTO menu_categories(id, position) VALUES(?, ?)", category.id, category.id); err != nil {
			db.Close()
			return nil, err
		}
		for _, x := range []struct{ lang, name string }{{"es", category.es}, {"en", category.en}} {
			if _, err := db.Exec("INSERT OR IGNORE INTO menu_category_translations(category_id, lang, name) VALUES(?, ?, ?)", category.id, x.lang, x.name); err != nil {
				db.Close()
				return nil, err
			}
		}
	}
	for _, update := range []struct {
		id       int
		lang     string
		old, new string
	}{
		{1, "es", "Cócteles", "Especialidades de la casa"},
		{1, "en", "Cocktails", "House highlights"},
		{2, "es", "Sin alcohol", "Cócteles favoritos"},
		{2, "en", "Alcohol-free", "Cocktail favourites"},
	} {
		if _, err := db.Exec("UPDATE menu_category_translations SET name=? WHERE category_id=? AND lang=? AND name=?", update.new, update.id, update.lang, update.old); err != nil {
			db.Close()
			return nil, err
		}
	}
	var itemCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM menu_items").Scan(&itemCount); err != nil {
		db.Close()
		return nil, err
	}
	if itemCount == 0 {
		for position, item := range []struct {
			categoryID int
			nameES     string
			nameEN     string
		}{
			{1, "Dragon Fruit Piña Colada", "Dragon Fruit Piña Colada"},
			{1, "Pink Flamingo", "Pink Flamingo"},
			{2, "Daiquiri de maracuyá", "Passion Fruit Daiquiri"},
			{2, "Mojito", "Mojito"},
			{2, "Piña Colada", "Piña Colada"},
		} {
			result, err := db.Exec("INSERT INTO menu_items(category_id, position, visible) VALUES(?, ?, 1)", item.categoryID, position)
			if err != nil {
				db.Close()
				return nil, err
			}
			id, err := result.LastInsertId()
			if err != nil {
				db.Close()
				return nil, err
			}
			for _, name := range []struct{ lang, text string }{{"es", item.nameES}, {"en", item.nameEN}} {
				if _, err := db.Exec("INSERT INTO menu_item_translations(item_id, lang, name) VALUES(?, ?, ?)", id, name.lang, name.text); err != nil {
					db.Close()
					return nil, err
				}
			}
		}
	}
	for _, feature := range []struct {
		id                               int
		section                          string
		position                         int
		titleES, bodyES, titleEN, bodyEN string
	}{
		{1, "story", 1, "Cócteles de colores", "Clásicos y especialidades que aportan color a la noche.", "Colourful cocktails", "Classics and house highlights bring colour to the night."},
		{2, "story", 2, "Terror y fantasía", "Figuras y objetos inesperados convierten el bar en un escenario.", "Horror and fantasy", "Figures and unexpected objects turn the bar into a scene."},
		{3, "story", 3, "Detalles steampunk", "Engranajes, metal y luces forman parte del recorrido.", "Steampunk details", "Gears, metal and light are part of the experience."},
		{4, "gallery", 1, "La terraza", "Una primera mirada antes de entrar.", "The terrace", "A first look before you step inside."},
		{5, "gallery", 2, "El interior", "Sombras, color y detalles en cada rincón.", "Inside the bar", "Shadow, colour and detail in every corner."},
		{6, "gallery", 3, "Los personajes", "Figuras del terror entre la decoración.", "The characters", "Horror figures among the decor."},
		{7, "gallery", 4, "En la copa", "Los cócteles también forman parte de la escena.", "In the glass", "The cocktails are part of the scene too."},
	} {
		if _, err := db.Exec("INSERT OR IGNORE INTO section_features(id, section_code, position) VALUES(?, ?, ?)", feature.id, feature.section, feature.position); err != nil {
			db.Close()
			return nil, err
		}
		for _, x := range []struct{ lang, title, body string }{
			{"es", feature.titleES, feature.bodyES},
			{"en", feature.titleEN, feature.bodyEN},
		} {
			if _, err := db.Exec(`INSERT OR IGNORE INTO section_feature_translations(feature_id, lang, title, body)
				VALUES(?, ?, ?, ?)`, feature.id, x.lang, x.title, x.body); err != nil {
				db.Close()
				return nil, err
			}
		}
	}
	return &App{db: db}, nil
}

func (a *App) Close() error { return a.db.Close() }

func (a *App) Hero(lang string) (Hero, error) {
	var h Hero
	err := a.db.QueryRow(`SELECT lang, eyebrow, title, intro, primary_text, primary_url, secondary_text, secondary_url, seo_title, seo_description, version
		FROM hero_translations WHERE lang = ?`, lang).Scan(&h.Lang, &h.Eyebrow, &h.Title, &h.Intro, &h.PrimaryText, &h.PrimaryURL, &h.SecondaryText, &h.SecondaryURL, &h.SEOTitle, &h.SEODescription, &h.Version)
	return h, err
}

func (a *App) SaveHero(h Hero) error {
	if h.Lang != "es" && h.Lang != "en" {
		return errors.New("invalid language")
	}
	if strings.TrimSpace(h.Title) == "" || strings.TrimSpace(h.Intro) == "" || strings.TrimSpace(h.SEOTitle) == "" {
		return errors.New("title, introduction and SEO title are required")
	}
	if !safeLocalURL(h.PrimaryURL) || !safeLocalURL(h.SecondaryURL) {
		return errors.New("buttons need a local path or section anchor")
	}
	result, err := a.db.Exec(`UPDATE hero_translations SET eyebrow=?, title=?, intro=?, primary_text=?, primary_url=?, secondary_text=?, secondary_url=?, seo_title=?, seo_description=?, version=version+1 WHERE lang=? AND version=?`,
		h.Eyebrow, h.Title, h.Intro, h.PrimaryText, h.PrimaryURL, h.SecondaryText, h.SecondaryURL, h.SEOTitle, h.SEODescription, h.Lang, h.Version)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("content changed in another session; reload before saving")
	}
	return nil
}

func safeLocalURL(s string) bool {
	return strings.HasPrefix(s, "#") && len(s) > 1 || strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "//")
}

func (a *App) Sections(lang string, includeHidden bool) ([]Section, error) {
	query := `SELECT s.code, t.lang, t.eyebrow, t.title, t.body, s.visible, t.version
		FROM sections s JOIN section_translations t ON t.code=s.code
		WHERE t.lang=?`
	if !includeHidden {
		query += " AND s.visible=1"
	}
	query += " ORDER BY s.position"
	rows, err := a.db.Query(query, lang)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sections []Section
	for rows.Next() {
		var s Section
		if err := rows.Scan(&s.Code, &s.Lang, &s.Eyebrow, &s.Title, &s.Body, &s.Visible, &s.Version); err != nil {
			return nil, err
		}
		sections = append(sections, s)
	}
	return sections, rows.Err()
}

func (a *App) Section(code, lang string) (Section, error) {
	var s Section
	err := a.db.QueryRow(`SELECT s.code, t.lang, t.eyebrow, t.title, t.body, s.visible, t.version
		FROM sections s JOIN section_translations t ON t.code=s.code WHERE s.code=? AND t.lang=?`, code, lang).
		Scan(&s.Code, &s.Lang, &s.Eyebrow, &s.Title, &s.Body, &s.Visible, &s.Version)
	return s, err
}

func (a *App) SaveSection(s Section) error {
	if s.Lang != "es" && s.Lang != "en" {
		return errors.New("invalid language")
	}
	if strings.TrimSpace(s.Title) == "" {
		return errors.New("section title is required")
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.Exec(`UPDATE section_translations SET eyebrow=?, title=?, body=?, version=version+1
		WHERE code=? AND lang=? AND version=?`, s.Eyebrow, s.Title, s.Body, s.Code, s.Lang, s.Version)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return errors.New("content changed in another session; reload before saving")
	}
	_, err = tx.Exec("UPDATE sections SET visible=? WHERE code=?", s.Visible, s.Code)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (a *App) CreateAdmin(username string) error {
	username = strings.TrimSpace(username)
	if len(username) < 3 || len(username) > 64 {
		return errors.New("username must be 3–64 characters")
	}
	fmt.Fprint(os.Stderr, "Password: ")
	raw, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return err
	}
	if len(raw) < 12 {
		return errors.New("password must be at least 12 characters")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	hash := argon2.IDKey(raw, salt, 1, 64*1024, 4, 32)
	encoded := "argon2id$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(hash)
	_, err = a.db.Exec(`INSERT INTO admin_users(username, password_hash) VALUES(?, ?)
		ON CONFLICT(username) DO UPDATE SET password_hash=excluded.password_hash`, username, encoded)
	return err
}

func (a *App) authenticate(username, password string) (int64, bool) {
	var id int64
	var encoded string
	err := a.db.QueryRow("SELECT id, password_hash FROM admin_users WHERE username=?", username).Scan(&id, &encoded)
	if err != nil {
		return 0, false
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 3 || parts[0] != "argon2id" {
		return 0, false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil {
		return 0, false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil || len(expected) != 32 {
		return 0, false
	}
	actual := argon2.IDKey([]byte(password), salt, 1, 64*1024, 4, 32)
	return id, subtleEqual(actual, expected)
}

func subtleEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := range a {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}

func (a *App) newSession(userID int64) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))
	_, err := a.db.Exec("INSERT INTO admin_sessions(token_hash, user_id, expires_at) VALUES (?, ?, ?)", hash[:], userID, time.Now().Add(12*time.Hour).Unix())
	return token, err
}

func (a *App) session(token string) bool {
	hash := sha256.Sum256([]byte(token))
	var userID int64
	err := a.db.QueryRow("SELECT user_id FROM admin_sessions WHERE token_hash=? AND expires_at>?", hash[:], time.Now().Unix()).Scan(&userID)
	return err == nil
}

func (a *App) deleteSession(token string) error {
	hash := sha256.Sum256([]byte(token))
	_, err := a.db.Exec("DELETE FROM admin_sessions WHERE token_hash=?", hash[:])
	return err
}

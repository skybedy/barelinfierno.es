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
		{Lang: "es", Eyebrow: "LOS CRISTIANOS · TENERIFE", Title: "EL INFIERNO", Intro: "Una noche diferente en el corazón de Los Cristianos.", PrimaryText: "Ver la carta", PrimaryURL: "#carta", SecondaryText: "Cómo llegar", SecondaryURL: "#visita", SEOTitle: "Bar El Infierno | Los Cristianos", SEODescription: "Bar El Infierno en Los Cristianos, Tenerife."},
		{Lang: "en", Eyebrow: "LOS CRISTIANOS · TENERIFE", Title: "EL INFIERNO", Intro: "A different night in the heart of Los Cristianos.", PrimaryText: "Explore the menu", PrimaryURL: "#menu", SecondaryText: "Find us", SecondaryURL: "#visit", SEOTitle: "Bar El Infierno | Los Cristianos", SEODescription: "Bar El Infierno in Los Cristianos, Tenerife."},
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

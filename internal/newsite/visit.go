package newsite

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

type Contact struct {
	Address      string
	Phone        string
	Email        string
	MapURL       string
	InstagramURL string
	TiktokURL    string
}

type Hours struct {
	Weekday    int
	NameES     string
	NameEN     string
	Opens      string
	Closes     string
	Closed     bool
	Configured bool
}

var clockTime = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

func (a *App) Contact() (Contact, error) {
	var c Contact
	err := a.db.QueryRow(`SELECT address, phone, email, map_url, instagram_url, tiktok_url
		FROM site_settings WHERE id=1`).Scan(&c.Address, &c.Phone, &c.Email, &c.MapURL, &c.InstagramURL, &c.TiktokURL)
	return c, err
}

func validHTTPS(value string) bool {
	if value == "" {
		return true
	}
	parsed, err := url.Parse(value)
	return err == nil && parsed.Scheme == "https" && parsed.Host != "" && parsed.User == nil
}

func (a *App) SaveContact(c Contact) error {
	if strings.ContainsAny(c.Email, "\r\n") || c.Email != "" && (!strings.Contains(c.Email, "@") || strings.Contains(c.Email, " ")) {
		return errors.New("invalid email")
	}
	if !validHTTPS(c.MapURL) || !validHTTPS(c.InstagramURL) || !validHTTPS(c.TiktokURL) {
		return errors.New("links must use https")
	}
	_, err := a.db.Exec(`UPDATE site_settings SET address=?, phone=?, email=?, map_url=?, instagram_url=?, tiktok_url=? WHERE id=1`,
		c.Address, c.Phone, c.Email, c.MapURL, c.InstagramURL, c.TiktokURL)
	return err
}

func (a *App) WeeklyHours() ([]Hours, error) {
	days := []struct{ es, en string }{
		{"Lunes", "Monday"}, {"Martes", "Tuesday"}, {"Miércoles", "Wednesday"},
		{"Jueves", "Thursday"}, {"Viernes", "Friday"}, {"Sábado", "Saturday"}, {"Domingo", "Sunday"},
	}
	hours := make([]Hours, 7)
	for i, day := range days {
		hours[i] = Hours{Weekday: i + 1, NameES: day.es, NameEN: day.en, Closed: true}
	}
	rows, err := a.db.Query("SELECT weekday, opens, closes, closed FROM opening_hours ORDER BY weekday")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var h Hours
		if err := rows.Scan(&h.Weekday, &h.Opens, &h.Closes, &h.Closed); err != nil {
			return nil, err
		}
		if h.Weekday < 1 || h.Weekday > 7 {
			return nil, fmt.Errorf("invalid weekday %d", h.Weekday)
		}
		hours[h.Weekday-1].Opens = h.Opens
		hours[h.Weekday-1].Closes = h.Closes
		hours[h.Weekday-1].Closed = h.Closed
		hours[h.Weekday-1].Configured = true
	}
	return hours, rows.Err()
}

func (a *App) SaveWeeklyHours(hours []Hours) error {
	if len(hours) != 7 {
		return errors.New("all seven weekdays are required")
	}
	for i, h := range hours {
		if h.Weekday != i+1 {
			return errors.New("invalid weekday order")
		}
		if !h.Closed && (!clockTime.MatchString(h.Opens) || !clockTime.MatchString(h.Closes) || h.Opens == h.Closes) {
			return fmt.Errorf("invalid opening interval for weekday %d", h.Weekday)
		}
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, h := range hours {
		if h.Closed {
			h.Opens, h.Closes = "", ""
		}
		if _, err := tx.Exec(`INSERT INTO opening_hours(weekday, opens, closes, closed) VALUES(?, ?, ?, ?)
			ON CONFLICT(weekday) DO UPDATE SET opens=excluded.opens, closes=excluded.closes, closed=excluded.closed`,
			h.Weekday, h.Opens, h.Closes, h.Closed); err != nil {
			return err
		}
	}
	return tx.Commit()
}

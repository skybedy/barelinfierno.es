package newsite

import (
	"errors"
	"strings"
)

type Feature struct {
	ID          int64
	SectionCode string
	Title       string
	Body        string
	TitleES     string
	BodyES      string
	TitleEN     string
	BodyEN      string
	Visible     bool
}

func (a *App) Features(sectionCode, lang string, includeHidden bool) ([]Feature, error) {
	query := `SELECT f.id, f.section_code, f.visible, es.title, es.body, en.title, en.body
		FROM section_features f
		JOIN section_feature_translations es ON es.feature_id=f.id AND es.lang='es'
		JOIN section_feature_translations en ON en.feature_id=f.id AND en.lang='en'
		WHERE f.section_code=?`
	if !includeHidden {
		query += " AND f.visible=1"
	}
	query += " ORDER BY f.position, f.id"
	rows, err := a.db.Query(query, sectionCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var features []Feature
	for rows.Next() {
		var f Feature
		if err := rows.Scan(&f.ID, &f.SectionCode, &f.Visible, &f.TitleES, &f.BodyES, &f.TitleEN, &f.BodyEN); err != nil {
			return nil, err
		}
		if lang == "en" {
			f.Title, f.Body = f.TitleEN, f.BodyEN
		} else {
			f.Title, f.Body = f.TitleES, f.BodyES
		}
		features = append(features, f)
	}
	return features, rows.Err()
}

func (a *App) SaveFeature(f Feature) error {
	if strings.TrimSpace(f.TitleES) == "" || strings.TrimSpace(f.TitleEN) == "" {
		return errors.New("feature titles are required in both languages")
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.Exec("UPDATE section_features SET visible=? WHERE id=? AND section_code=?", f.Visible, f.ID, f.SectionCode)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return errors.New("feature not found")
	}
	for _, x := range []struct{ lang, title, body string }{
		{"es", f.TitleES, f.BodyES},
		{"en", f.TitleEN, f.BodyEN},
	} {
		if _, err := tx.Exec(`UPDATE section_feature_translations SET title=?, body=?
			WHERE feature_id=? AND lang=?`, x.title, x.body, f.ID, x.lang); err != nil {
			return err
		}
	}
	return tx.Commit()
}

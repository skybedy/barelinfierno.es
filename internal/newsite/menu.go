package newsite

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type MenuItem struct {
	ID            int64
	CategoryID    int64
	Name          string
	Description   string
	NameES        string
	NameEN        string
	DescriptionES string
	DescriptionEN string
	PriceCents    sql.NullInt64
	PriceText     string
	Visible       bool
	Version       int
}

type MenuCategory struct {
	ID      int64
	NameES  string
	NameEN  string
	Name    string
	Visible bool
	Items   []MenuItem
}

func (a *App) Menu() ([]MenuCategory, error) {
	rows, err := a.db.Query(`SELECT c.id, es.name, en.name, c.visible
		FROM menu_categories c
		JOIN menu_category_translations es ON es.category_id=c.id AND es.lang='es'
		JOIN menu_category_translations en ON en.category_id=c.id AND en.lang='en'
		ORDER BY c.position, c.id`)
	if err != nil {
		return nil, err
	}
	var categories []MenuCategory
	for rows.Next() {
		var c MenuCategory
		if err := rows.Scan(&c.ID, &c.NameES, &c.NameEN, &c.Visible); err != nil {
			rows.Close()
			return nil, err
		}
		categories = append(categories, c)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	for i := range categories {
		items, err := a.menuItems(categories[i].ID)
		if err != nil {
			return nil, err
		}
		categories[i].Items = items
	}
	return categories, nil
}

func (a *App) menuItems(categoryID int64) ([]MenuItem, error) {
	rows, err := a.db.Query(`SELECT i.id, i.category_id, i.price_cents, i.visible, i.version,
		es.name, es.description, en.name, en.description
		FROM menu_items i
		JOIN menu_item_translations es ON es.item_id=i.id AND es.lang='es'
		JOIN menu_item_translations en ON en.item_id=i.id AND en.lang='en'
		WHERE i.category_id=? ORDER BY i.position, i.id`, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []MenuItem
	for rows.Next() {
		var item MenuItem
		if err := rows.Scan(&item.ID, &item.CategoryID, &item.PriceCents, &item.Visible, &item.Version,
			&item.NameES, &item.DescriptionES, &item.NameEN, &item.DescriptionEN); err != nil {
			return nil, err
		}
		item.PriceText = formatPrice(item.PriceCents)
		items = append(items, item)
	}
	return items, rows.Err()
}

func (a *App) PublicMenu(lang string) ([]MenuCategory, error) {
	categories, err := a.Menu()
	if err != nil {
		return nil, err
	}
	var visible []MenuCategory
	for _, category := range categories {
		if !category.Visible {
			continue
		}
		if lang == "en" {
			category.Name = category.NameEN
		} else {
			category.Name = category.NameES
		}
		var items []MenuItem
		for _, item := range category.Items {
			if !item.Visible {
				continue
			}
			if lang == "en" {
				if strings.TrimSpace(item.NameEN) == "" {
					continue
				}
				item.Name = item.NameEN
				item.Description = item.DescriptionEN
			} else if strings.TrimSpace(item.NameES) == "" {
				continue
			} else {
				item.Name = item.NameES
				item.Description = item.DescriptionES
			}
			items = append(items, item)
		}
		if len(items) > 0 {
			category.Items = items
			visible = append(visible, category)
		}
	}
	return visible, nil
}

func parsePrice(value string) (sql.NullInt64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return sql.NullInt64{}, nil
	}
	whole, fraction, hasFraction := strings.Cut(value, ".")
	if whole == "" || strings.HasPrefix(whole, "-") {
		return sql.NullInt64{}, errors.New("price must be a non-negative amount")
	}
	euros, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || euros > 10000 {
		return sql.NullInt64{}, errors.New("price is out of range")
	}
	cents := int64(0)
	if hasFraction {
		if len(fraction) == 1 {
			fraction += "0"
		}
		if len(fraction) != 2 {
			return sql.NullInt64{}, errors.New("use at most two decimal places")
		}
		cents, err = strconv.ParseInt(fraction, 10, 64)
		if err != nil {
			return sql.NullInt64{}, errors.New("invalid price")
		}
	}
	return sql.NullInt64{Int64: euros*100 + cents, Valid: true}, nil
}

func formatPrice(value sql.NullInt64) string {
	if !value.Valid {
		return ""
	}
	return fmt.Sprintf("%d.%02d", value.Int64/100, value.Int64%100)
}

func (a *App) SaveMenuItem(item MenuItem) error {
	if strings.TrimSpace(item.NameES) == "" {
		return errors.New("Spanish name is required")
	}
	if item.PriceCents.Valid && (item.PriceCents.Int64 < 0 || item.PriceCents.Int64 > 1_000_000) {
		return errors.New("price is out of range")
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if item.ID == 0 {
		result, err := tx.Exec("INSERT INTO menu_items(category_id, price_cents, visible) VALUES(?, ?, ?)", item.CategoryID, item.PriceCents, item.Visible)
		if err != nil {
			return err
		}
		item.ID, err = result.LastInsertId()
		if err != nil {
			return err
		}
	} else {
		result, err := tx.Exec(`UPDATE menu_items SET category_id=?, price_cents=?, visible=?, version=version+1
			WHERE id=? AND version=?`, item.CategoryID, item.PriceCents, item.Visible, item.ID, item.Version)
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if count != 1 {
			return errors.New("menu item changed in another session; reload before saving")
		}
	}
	for _, translation := range []struct{ lang, name, description string }{
		{"es", item.NameES, item.DescriptionES},
		{"en", item.NameEN, item.DescriptionEN},
	} {
		if _, err := tx.Exec(`INSERT INTO menu_item_translations(item_id, lang, name, description)
			VALUES(?, ?, ?, ?) ON CONFLICT(item_id, lang) DO UPDATE SET name=excluded.name, description=excluded.description`,
			item.ID, translation.lang, translation.name, translation.description); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (a *App) SaveMenuCategory(category MenuCategory) error {
	if strings.TrimSpace(category.NameES) == "" || strings.TrimSpace(category.NameEN) == "" {
		return errors.New("category names are required in both languages")
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if category.ID == 0 {
		result, err := tx.Exec("INSERT INTO menu_categories(position, visible) VALUES((SELECT COALESCE(MAX(position), 0)+1 FROM menu_categories), ?)", category.Visible)
		if err != nil {
			return err
		}
		category.ID, err = result.LastInsertId()
		if err != nil {
			return err
		}
	} else {
		result, err := tx.Exec("UPDATE menu_categories SET visible=? WHERE id=?", category.Visible, category.ID)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil || n != 1 {
			return errors.New("category not found")
		}
	}
	for _, translation := range []struct{ lang, name string }{{"es", category.NameES}, {"en", category.NameEN}} {
		if _, err := tx.Exec(`INSERT INTO menu_category_translations(category_id, lang, name) VALUES(?, ?, ?)
			ON CONFLICT(category_id, lang) DO UPDATE SET name=excluded.name`, category.ID, translation.lang, translation.name); err != nil {
			return err
		}
	}
	return tx.Commit()
}

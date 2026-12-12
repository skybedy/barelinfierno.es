package newsite

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestMenuPriceAndLanguagePublication(t *testing.T) {
	app, err := Open(filepath.Join(t.TempDir(), "menu.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	price, err := parsePrice("8.50")
	if err != nil || !price.Valid || price.Int64 != 850 {
		t.Fatalf("unexpected price: %+v, %v", price, err)
	}
	if _, err := parsePrice("8.501"); err == nil {
		t.Fatal("accepted more than two decimal places")
	}
	if err := app.SaveMenuItem(MenuItem{CategoryID: 1, NameES: "Cóctel de prueba", PriceCents: price, Visible: true}); err != nil {
		t.Fatal(err)
	}
	es, err := app.PublicMenu("es")
	if err != nil {
		t.Fatalf("Spanish menu: %+v, %v", es, err)
	}
	var item MenuItem
	for _, category := range es {
		for _, candidate := range category.Items {
			if candidate.NameES == "Cóctel de prueba" {
				item = candidate
			}
		}
	}
	if item.ID == 0 || item.PriceText != "8.50" {
		t.Fatalf("new Spanish menu item missing: %+v", item)
	}
	en, err := app.PublicMenu("en")
	if err != nil {
		t.Fatal(err)
	}
	for _, category := range en {
		for _, candidate := range category.Items {
			if candidate.ID == item.ID {
				t.Fatal("untranslated item appeared in English menu")
			}
		}
	}
	item.NameEN = "Test cocktail"
	if err := app.SaveMenuItem(item); err != nil {
		t.Fatal(err)
	}
	en, err = app.PublicMenu("en")
	found := false
	for _, category := range en {
		for _, candidate := range category.Items {
			found = found || candidate.ID == item.ID && candidate.Name == "Test cocktail"
		}
	}
	if err != nil || !found {
		t.Fatalf("English menu after translation: %+v, %v", en, err)
	}
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/en/", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Test cocktail") || !strings.Contains(response.Body.String(), "8.50 €") {
		t.Fatalf("rendered English menu: status %d, body length %d", response.Code, response.Body.Len())
	}
}

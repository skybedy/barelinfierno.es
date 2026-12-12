package newsite

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestContactAndOvernightHours(t *testing.T) {
	app, err := Open(filepath.Join(t.TempDir(), "visit.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if err := app.SaveContact(Contact{Address: "Calle de prueba 8", Email: "bar@example.com", MapURL: "https://maps.example.com/bar"}); err != nil {
		t.Fatal(err)
	}
	hours, err := app.WeeklyHours()
	if err != nil {
		t.Fatal(err)
	}
	hours[0].Closed = false
	hours[0].Opens = "19:00"
	hours[0].Closes = "02:00"
	if err := app.SaveWeeklyHours(hours); err != nil {
		t.Fatal(err)
	}
	saved, err := app.WeeklyHours()
	if err != nil || saved[0].Closed || saved[0].Opens != "19:00" || saved[0].Closes != "02:00" {
		t.Fatalf("overnight opening interval: %+v, %v", saved, err)
	}
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	body := response.Body.String()
	if response.Code != http.StatusOK || !strings.Contains(body, "Calle de prueba 8") || !strings.Contains(body, "19:00 – 02:00") {
		t.Fatalf("public visit section: status %d, body length %d", response.Code, len(body))
	}
}

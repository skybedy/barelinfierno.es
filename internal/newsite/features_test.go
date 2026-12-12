package newsite

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestReferenceInspiredContentIsEditableInBothLanguages(t *testing.T) {
	app, err := Open(filepath.Join(t.TempDir(), "content.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	es, err := app.Hero("es")
	if err != nil || !strings.Contains(es.Intro, "steampunk") {
		t.Fatalf("Spanish intro: %+v, %v", es, err)
	}
	story, err := app.Features("story", "es", false)
	if err != nil || len(story) != 3 {
		t.Fatalf("story cards: %+v, %v", story, err)
	}
	gallery, err := app.Features("gallery", "en", false)
	if err != nil || len(gallery) != 4 {
		t.Fatalf("gallery cards: %+v, %v", gallery, err)
	}
	story[0].TitleES = "Nueva tarjeta"
	if err := app.SaveFeature(story[0]); err != nil {
		t.Fatal(err)
	}
	updatedES, _ := app.Features("story", "es", false)
	updatedEN, _ := app.Features("story", "en", false)
	if updatedES[0].Title != "Nueva tarjeta" || updatedEN[0].Title == "Nueva tarjeta" {
		t.Fatalf("translations leaked: es=%q en=%q", updatedES[0].Title, updatedEN[0].Title)
	}
}

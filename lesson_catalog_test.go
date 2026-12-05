package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLessonCatalogLoadsAndFiltersLanguage(t *testing.T) {
	catalog, err := newLessonCatalog("")
	if err != nil {
		t.Fatal(err)
	}
	if got := len(catalog.forLanguage("en")); got != 1 {
		t.Fatalf("English lesson count = %d, want 1", got)
	}
	if _, ok := catalog.get("demo", "ja"); ok {
		t.Fatal("English lesson must not be returned for Japanese")
	}
}

func TestLessonCatalogRejectsInvalidPack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lessons.json")
	if err := os.WriteFile(path, []byte(`[{"id":"bad","language":"en","title":"Bad","questions":[{"id":"q1","type":"vocab","options":["one"],"answer":0}]}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := newLessonCatalog(path); err == nil {
		t.Fatal("expected malformed lesson pack to be rejected")
	}
}

func TestLessonCatalogLoadsCustomPack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lessons.json")
	contents := `[{"id":"en-greetings","language":"en","title":"Greetings","questions":[{"id":"hello","type":"vocab","title":"Meaning?","options":["Hello","Bye","Thanks","Please"],"answer":0,"word":"hello","translation":"xin chào","explanation":"Hello means xin chào."}]}]`
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	catalog, err := newLessonCatalog(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(catalog.forLanguage("en")); got != 1 {
		t.Fatalf("custom lesson count = %d, want 1", got)
	}
}

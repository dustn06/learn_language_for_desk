package main

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDemoLessonHasAllExerciseTypes(t *testing.T) {
	got := demoLesson()
	if got.ID != "demo" || len(got.Questions) < 4 {
		t.Fatalf("unexpected lesson: id=%q questions=%d", got.ID, len(got.Questions))
	}
	found := map[string]bool{}
	for _, q := range got.Questions {
		found[q.Type] = true
	}
	for _, kind := range []string{"vocab", "blank", "listen", "write"} {
		if !found[kind] {
			t.Errorf("lesson is missing %q question type", kind)
		}
	}
}

func TestProgressPersistsByLanguage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "progress.json")
	store, err := newProgressStore(path)
	if err != nil {
		t.Fatal(err)
	}
	want := learnerProgress{Language: "en", Completed: 2, CorrectAnswers: 9, StudyMinutes: 30, StreakDays: 4}
	if err := store.put(want); err != nil {
		t.Fatal(err)
	}
	reloaded, err := newProgressStore(path)
	if err != nil {
		t.Fatal(err)
	}
	got := reloaded.get("en")
	if got.Completed != want.Completed || got.CorrectAnswers != want.CorrectAnswers || got.StudyMinutes != want.StudyMinutes {
		t.Fatalf("persisted progress = %#v, want %#v", got, want)
	}
	if got.UpdatedAt.IsZero() {
		t.Fatal("expected updated timestamp")
	}
}

func TestProgressRejectsNegativeValues(t *testing.T) {
	store, err := newProgressStore(filepath.Join(t.TempDir(), "progress.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.put(learnerProgress{Language: "en", Completed: -1}); !errors.Is(err, errInvalidProgress) {
		t.Fatalf("put error = %v, want %v", err, errInvalidProgress)
	}
	if _, err := os.Stat(store.path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected progress file stat error: %v", err)
	}
}

func TestLessonEndpointRejectsUnknownLesson(t *testing.T) {
	store, err := newProgressStore(filepath.Join(t.TempDir(), "progress.json"))
	if err != nil {
		t.Fatal(err)
	}
	s := &server{progress: store}
	r := httptest.NewRequest("GET", "/api/lessons/missing", nil)
	r.SetPathValue("id", "missing")
	w := httptest.NewRecorder()
	s.getLesson(w, r)
	if w.Code != 404 {
		t.Fatalf("status = %d, want 404", w.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body["error"] == "" {
		t.Fatalf("invalid error response: %q, err=%v", w.Body.String(), err)
	}
}

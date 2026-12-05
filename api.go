package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

type server struct{ progress *progressStore }

func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) listLanguages(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, languages)
}

func (s *server) listLessons(w http.ResponseWriter, r *http.Request) {
	code := normalizeLanguage(r.URL.Query().Get("language"))
	if code == "" {
		code = "en"
	}
	if _, ok := findLanguage(code); !ok {
		writeError(w, http.StatusBadRequest, "unsupported language code")
		return
	}
	lesson := demoLesson()
	lesson.Language = code
	writeJSON(w, http.StatusOK, []lesson{lesson})
}

func (s *server) getLesson(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("id") != "demo" {
		writeError(w, http.StatusNotFound, "lesson not found")
		return
	}
	code := normalizeLanguage(r.URL.Query().Get("language"))
	if code == "" {
		code = "en"
	}
	if _, ok := findLanguage(code); !ok {
		writeError(w, http.StatusBadRequest, "unsupported language code")
		return
	}
	lesson := demoLesson()
	lesson.Language = code
	writeJSON(w, http.StatusOK, lesson)
}

func (s *server) getProgress(w http.ResponseWriter, r *http.Request) {
	code := normalizeLanguage(r.URL.Query().Get("language"))
	if code == "" {
		code = "en"
	}
	if _, ok := findLanguage(code); !ok {
		writeError(w, http.StatusBadRequest, "unsupported language code")
		return
	}
	writeJSON(w, http.StatusOK, s.progress.get(code))
}

func (s *server) putProgress(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var value learnerProgress
	if err := decoder.Decode(&value); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON progress")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "request must contain one JSON object")
		return
	}
	value.Language = normalizeLanguage(value.Language)
	if _, ok := findLanguage(value.Language); !ok {
		writeError(w, http.StatusBadRequest, "unsupported language code")
		return
	}
	if err := s.progress.put(value); err != nil {
		status := http.StatusInternalServerError
		message := "could not save progress"
		if errors.Is(err, errInvalidProgress) {
			status = http.StatusBadRequest
			message = err.Error()
		}
		writeError(w, status, message)
		return
	}
	writeJSON(w, http.StatusOK, s.progress.get(value.Language))
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": strings.TrimSpace(message)})
}

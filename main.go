package main

import (
	"embed"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed web/*
var app embed.FS

func main() {
	dataDir := os.Getenv("LINGUA_DATA_DIR")
	if dataDir == "" {
		dataDir = "data"
	}

	progress, err := newProgressStore(filepath.Join(dataDir, "progress.json"))
	if err != nil {
		log.Fatalf("load progress store: %v", err)
	}

	lessons, err := newLessonCatalog(os.Getenv("LESSONS_FILE"))
	if err != nil {
		log.Fatalf("load lesson catalog: %v", err)
	}
	webFiles, err := fs.Sub(app, "web")
	if err != nil {
		log.Fatalf("load embedded web files: %v", err)
	}

	api := &server{progress: progress, lessons: lessons, assistant: newAssistantServiceFromEnv()}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", api.health)
	mux.HandleFunc("GET /api/languages", api.listLanguages)
	mux.HandleFunc("GET /api/lessons", api.listLessons)
	mux.HandleFunc("GET /api/lessons/{id}", api.getLesson)
	mux.HandleFunc("GET /api/progress", api.getProgress)
	mux.HandleFunc("PUT /api/progress", api.putProgress)
	mux.HandleFunc("GET /api/assistant/status", api.assistantStatus)
	mux.HandleFunc("POST /api/assistant/chat", api.assistantChat)
	mux.Handle("/web/", http.StripPrefix("/web/", http.FileServer(http.FS(webFiles))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		page, err := app.ReadFile("web/index.html")
		if err != nil {
			http.Error(w, "could not load application", http.StatusInternalServerError)
			return
		}
		html := strings.Replace(string(page), "</head>", "  <link rel=\"stylesheet\" href=\"/web/assistant.css\">\n</head>", 1)
		html = strings.Replace(html, "</body>", "  <script src=\"/web/assistant.js\"></script>\n</body>", 1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeContent(w, r, "index.html", time.Time{}, strings.NewReader(html))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	address := "127.0.0.1:" + port
	web := &http.Server{
		Addr:              address,
		Handler:           requestLogger(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Lingua Desk is ready at http://%s", address)
	if err := web.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(started).Round(time.Millisecond))
	})
}

func validLanguageCode(code string) bool {
	if len(code) < 2 || len(code) > 12 {
		return false
	}
	for _, r := range code {
		if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '-' {
			return false
		}
	}
	return true
}

func normalizeLanguage(code string) string { return strings.ToLower(strings.TrimSpace(code)) }

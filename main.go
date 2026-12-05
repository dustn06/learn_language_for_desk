package main

import (
	"embed"
	"encoding/json"
	"log"
	"net/http"
	"os"
)

//go:embed web/*
var app embed.FS

type language struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Flag string `json:"flag"`
}

// This is an intentionally small starter catalog. Google Translate does not
// cover all ~7,200 living languages; the UI labels this as an expansion goal.
var languages = []language{
	{"en", "Tiếng Anh", "🇬🇧"}, {"ja", "Tiếng Nhật", "🇯🇵"}, {"ko", "Tiếng Hàn", "🇰🇷"},
	{"fr", "Tiếng Pháp", "🇫🇷"}, {"es", "Tiếng Tây Ban Nha", "🇪🇸"}, {"de", "Tiếng Đức", "🇩🇪"},
	{"zh", "Tiếng Trung", "🇨🇳"}, {"it", "Tiếng Ý", "🇮🇹"}, {"pt", "Tiếng Bồ Đào Nha", "🇧🇷"},
	{"th", "Tiếng Thái", "🇹🇭"}, {"vi", "Tiếng Việt", "🇻🇳"}, {"ru", "Tiếng Nga", "🇷🇺"},
	{"ar", "Tiếng Ả Rập", "🇸🇦"}, {"hi", "Tiếng Hindi", "🇮🇳"}, {"id", "Tiếng Indonesia", "🇮🇩"},
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/languages", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(languages)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.Handle("/", http.FileServer(http.FS(app)))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Lingua Desk is ready at http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

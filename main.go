package main

import (
	"bufio"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/fixito-tech/API_Musique/musique"
)

// loadEnv lit les lignes CLE=valeur d'un fichier local, s'il existe.
// Les variables déjà définies dans le système ne sont pas remplacées.
func loadEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	s := bufio.NewScanner(f)
	for s.Scan() {
		key, value, ok := strings.Cut(strings.TrimSpace(s.Text()), "=")
		if !ok || strings.HasPrefix(key, "#") {
			continue
		}
		key = strings.TrimSpace(key)
		if os.Getenv(key) == "" {
			os.Setenv(key, strings.Trim(strings.TrimSpace(value), `"'`))
		}
	}
}

// Réponse envoyée à la page web pour une recherche.
type searchResponse struct {
	Query   string             `json:"query"`
	Artists []musique.MBArtist `json:"artists"` // MusicBrainz
	Top     []musique.LFTrack  `json:"top"`     // Last.fm (vide sans clé)
	Tracks  []musique.DZTrack  `json:"tracks"`  // Deezer
	Total   int                `json:"total"`
	Errors  map[string]string  `json:"errors,omitempty"`
}

func main() {
	loadEnv(".env")
	c := musique.New(musique.NewConfig())

	// Page d'accueil : le site.
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "index.html")
	})

	// API appelée par la page : /api/search?q=daft+punk
	http.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		if q == "" {
			http.Error(w, "paramètre q manquant", http.StatusBadRequest)
			return
		}

		res := searchResponse{Query: q, Errors: map[string]string{}}
		var err error

		if res.Artists, err = c.MBSearchArtist(q); err != nil {
			res.Errors["musicbrainz"] = err.Error()
		}
		if len(res.Artists) > 5 {
			res.Artists = res.Artists[:5]
		}

		if os.Getenv("LASTFM_API_KEY") != "" {
			if res.Top, err = c.LFTopTracks(q); err != nil {
				res.Errors["lastfm"] = err.Error()
			}
			if len(res.Top) > 10 {
				res.Top = res.Top[:10]
			}
		}

		if res.Tracks, res.Total, err = c.DZSearch(q, 12); err != nil {
			res.Errors["deezer"] = err.Error()
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(res)
	})

	addr := "localhost:8080"
	log.Printf("Site lancé : ouvre http://%s dans ton navigateur (Ctrl+C pour arrêter)", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

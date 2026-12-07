package main

import (
	"bufio"
	"fmt"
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

func main() {
	loadEnv(".env")
	c := musique.New(musique.NewConfig())

	// MusicBrainz
	artists, _ := c.MBSearchArtist("Daft Punk")
	for _, a := range artists {
		fmt.Printf("[MB] %s (%s)\n", a.Name, a.ID)
	}

	// Last.fm
	tracks, _ := c.LFTopTracks("Daft Punk")
	for _, t := range tracks {
		fmt.Printf("[LF] %s\n", t.Name)
	}

	// Deezer
	res, total, _ := c.DZSearch("Daft Punk", 5)
	fmt.Printf("[DZ] %d résultats (total: %d)\n", len(res), total)
	for _, t := range res {
		fmt.Printf("  %s - %s (%d:%02d)\n", t.Artist.Name, t.Title, t.Duration/60, t.Duration%60)
	}
}   
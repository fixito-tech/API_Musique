package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/fixito-tech/API_Musique/musique"
)

func main() {
	client := musique.New(musique.NewConfig())

	// Quand on va sur http://localhost:8080, on envoie la page du site
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	// Quand la page demande /recherche?q=..., on cherche sur Deezer
	// et on renvoie les morceaux en JSON
	http.HandleFunc("/recherche", func(w http.ResponseWriter, r *http.Request) {
		texte := r.URL.Query().Get("q")

		morceaux, _, err := client.DZSearch(texte, 12)
		if err != nil {
			http.Error(w, "Erreur Deezer", 500)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(morceaux)
	})

	fmt.Println("Le site tourne sur http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

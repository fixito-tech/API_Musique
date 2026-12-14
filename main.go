package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/fixito-tech/API_Musique/musique"
)

var client = musique.New()
var favoris *Favoris

func main() {
	chargerTemplates()
	favoris = chargerFavoris(fichierFavoris)

	// On charge les morceaux depuis Deezer une seule fois, avant d'ouvrir le site.
	// Si Deezer ne répond pas, le site ne peut rien afficher : on s'arrête.
	fmt.Println("Chargement des morceaux depuis Deezer...")
	var err error
	morceaux, genres, err = chargerCollection()
	if err != nil {
		log.Fatal("Impossible de charger les morceaux depuis Deezer : ", err)
	}
	fmt.Println(len(morceaux), "morceaux chargés")

	// Fichiers CSS et images
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Pages du site
	http.HandleFunc("/", accueilHandler)
	http.HandleFunc("/collection", collectionHandler)
	http.HandleFunc("/recherche", rechercheHandler)
	http.HandleFunc("/morceau", morceauHandler)
	http.HandleFunc("/favoris", favorisHandler)
	http.HandleFunc("/favoris/ajouter", ajouterFavoriHandler)
	http.HandleFunc("/favoris/retirer", retirerFavoriHandler)
	http.HandleFunc("/a-propos", aProposHandler)

	// Port 8080 par défaut, ou celui de la variable d'environnement PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Le site tourne sur http://localhost:" + port)
	log.Fatal(http.ListenAndServe("localhost:"+port, nil))
}

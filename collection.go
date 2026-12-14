package main

import (
	"errors"
	"log"

	"github.com/fixito-tech/API_Musique/musique"
)

const (
	maxGenres        = 12 // nombre de genres chargés
	morceauxParGenre = 50 // nombre de morceaux par genre
)

// La collection : tous les morceaux récupérés sur Deezer, et la liste des genres.
// Elle est remplie UNE SEULE FOIS, au démarrage du serveur (dans main.go).
// Ensuite on ne fait que la lire : la recherche, les filtres et la pagination
// travaillent tous sur cette liste.
var morceaux []musique.Morceau
var genres []string

// trouverDansCollection cherche un morceau par son id dans la collection.
func trouverDansCollection(id int) (musique.Morceau, bool) {
	for _, m := range morceaux {
		if m.ID == id {
			return m, true
		}
	}
	return musique.Morceau{}, false
}

// chargerCollection récupère les genres, puis le top de chaque genre.
func chargerCollection() ([]musique.Morceau, []string, error) {
	genresAPI, err := client.Genres()
	if err != nil {
		return nil, nil, err
	}

	var liste []musique.Morceau
	var noms []string
	dejaVu := map[int]bool{}

	for _, g := range genresAPI {
		if g.ID == 0 || g.ID == 457 { // "Tous" et "Livres audio"
			continue
		}
		if len(noms) == maxGenres {
			break
		}

		top, err := client.TopGenre(g.ID, morceauxParGenre)
		if err != nil {
			log.Println("genre", g.Name, "ignoré :", err)
			continue
		}

		noms = append(noms, g.Name)
		for _, m := range top {
			if dejaVu[m.ID] { // un même morceau peut être dans plusieurs tops
				continue
			}
			dejaVu[m.ID] = true
			m.Genre = g.Name
			liste = append(liste, m)
		}
	}

	if len(liste) == 0 {
		return nil, nil, errors.New("aucun morceau récupéré")
	}
	return liste, noms, nil
}

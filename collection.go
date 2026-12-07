package main

import (
	"errors"
	"log"
	"sync"
	"time"

	"github.com/fixito-tech/API_Musique/musique"
)

const (
	dureeCache       = 15 * time.Minute // on redemande à Deezer toutes les 15 min
	maxGenres        = 12               // nombre de genres chargés
	morceauxParGenre = 50               // nombre de morceaux par genre
)

// Collection garde en mémoire tous les morceaux récupérés sur Deezer.
// La recherche, les filtres et la pagination travaillent sur cette liste.
type Collection struct {
	mu       sync.Mutex
	morceaux []musique.Morceau
	genres   []string
	chargeLe time.Time
}

// Donnees renvoie les morceaux et les genres, en les rechargeant si besoin.
func (c *Collection) Donnees() ([]musique.Morceau, []string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.morceaux) > 0 && time.Since(c.chargeLe) < dureeCache {
		return c.morceaux, c.genres, nil
	}

	morceaux, genres, err := chargerDepuisDeezer()
	if err != nil {
		// Si Deezer ne répond plus, on garde les anciennes données si on en a
		if len(c.morceaux) > 0 {
			log.Println("Deezer indisponible, on garde l'ancienne collection :", err)
			return c.morceaux, c.genres, nil
		}
		return nil, nil, err
	}

	c.morceaux, c.genres, c.chargeLe = morceaux, genres, time.Now()
	return morceaux, genres, nil
}

// Trouver cherche un morceau par son id dans la collection déjà chargée.
func (c *Collection) Trouver(id int) (musique.Morceau, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, m := range c.morceaux {
		if m.ID == id {
			return m, true
		}
	}
	return musique.Morceau{}, false
}

// chargerDepuisDeezer récupère les genres, puis le top de chaque genre.
func chargerDepuisDeezer() ([]musique.Morceau, []string, error) {
	genresAPI, err := client.Genres()
	if err != nil {
		return nil, nil, err
	}

	var morceaux []musique.Morceau
	var genres []string
	dejaVu := map[int]bool{}

	for _, g := range genresAPI {
		if g.ID == 0 || g.ID == 457 { // "Tous" et "Livres audio"
			continue
		}
		if len(genres) == maxGenres {
			break
		}

		top, err := client.TopGenre(g.ID, morceauxParGenre)
		if err != nil {
			log.Println("genre", g.Name, "ignoré :", err)
			continue
		}

		genres = append(genres, g.Name)
		for _, m := range top {
			if dejaVu[m.ID] { // un même morceau peut être dans plusieurs tops
				continue
			}
			dejaVu[m.ID] = true
			m.Genre = g.Name
			morceaux = append(morceaux, m)
		}
	}

	if len(morceaux) == 0 {
		return nil, nil, errors.New("aucun morceau récupéré")
	}
	return morceaux, genres, nil
}

package main

import (
	"net/url"

	"github.com/fixito-tech/API_Musique/musique"
)

// Filtres choisis par l'utilisateur sur la page collection.
// Une valeur vide veut dire « pas de filtre ».
type Filtres struct {
	Genre     string // ex : "Pop"
	Duree     string // "courte" (< 3 min), "moyenne" (3 à 4 min), "longue" (> 4 min)
	Explicite string // "oui" ou "non"
}

// lireFiltres récupère les filtres dans l'adresse (?genre=Pop&duree=courte...).
func lireFiltres(params url.Values) Filtres {
	return Filtres{
		Genre:     params.Get("genre"),
		Duree:     params.Get("duree"),
		Explicite: params.Get("explicite"),
	}
}

// filtrer garde seulement les morceaux qui respectent TOUS les filtres.
func filtrer(morceaux []musique.Morceau, f Filtres) []musique.Morceau {
	var resultats []musique.Morceau
	for _, m := range morceaux {
		if f.Genre != "" && m.Genre != f.Genre {
			continue
		}
		if f.Duree != "" && categorieDuree(m.Duration) != f.Duree {
			continue
		}
		if f.Explicite == "oui" && !m.Explicit {
			continue
		}
		if f.Explicite == "non" && m.Explicit {
			continue
		}
		resultats = append(resultats, m)
	}
	return resultats
}

// categorieDuree range une durée (en secondes) dans une catégorie.
func categorieDuree(secondes int) string {
	switch {
	case secondes < 180:
		return "courte"
	case secondes <= 240:
		return "moyenne"
	default:
		return "longue"
	}
}

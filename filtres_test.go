package main

import "testing"

func TestFiltrer(t *testing.T) {
	cas := []struct {
		nom     string
		filtres Filtres
		nombre  int
	}{
		{"sans filtre", Filtres{}, 3},
		{"genre", Filtres{Genre: "Pop"}, 1},
		{"durée longue", Filtres{Duree: "longue"}, 2},
		{"explicite", Filtres{Explicite: "oui"}, 1},
		{"cumulés", Filtres{Duree: "longue", Explicite: "non"}, 1},
		{"aucun résultat", Filtres{Genre: "Pop", Duree: "longue"}, 0},
	}
	for _, c := range cas {
		if got := len(filtrer(morceauxTest, c.filtres)); got != c.nombre {
			t.Errorf("%s : %d résultats, attendu %d", c.nom, got, c.nombre)
		}
	}
}

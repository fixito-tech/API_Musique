package main

import (
	"net/url"
	"testing"

	"github.com/fixito-tech/API_Musique/musique"
)

func TestPaginer(t *testing.T) {
	// 25 morceaux numérotés de 1 à 25
	var morceaux []musique.Morceau
	for i := 1; i <= 25; i++ {
		morceaux = append(morceaux, musique.Morceau{ID: i})
	}

	cas := []struct {
		params     string
		nombre     int // morceaux sur la page
		premierID  int
		page       int
		totalPages int
	}{
		{"", 10, 1, 1, 3},                   // valeurs par défaut
		{"page=3", 5, 21, 3, 3},             // dernière page incomplète
		{"par_page=20&page=2", 5, 21, 2, 2}, // 20 par page
		{"par_page=30", 25, 1, 1, 1},        // tout tient sur une page
		{"par_page=7", 10, 1, 1, 3},         // valeur interdite : retour à 10
		{"page=99", 5, 21, 3, 3},            // page trop grande : dernière page
		{"page=abc", 10, 1, 1, 3},           // page invalide : première page
	}
	for _, c := range cas {
		params, _ := url.ParseQuery(c.params)
		page, p := paginer(morceaux, "/collection", params)
		if len(page) != c.nombre || page[0].ID != c.premierID || p.Page != c.page || p.TotalPages != c.totalPages {
			t.Errorf("%q : %d morceaux dès l'id %d, page %d/%d ; attendu %d dès %d, page %d/%d",
				c.params, len(page), page[0].ID, p.Page, p.TotalPages, c.nombre, c.premierID, c.page, c.totalPages)
		}
	}

	// Liste vide : pas de plantage
	if page, p := paginer(nil, "/collection", url.Values{}); len(page) != 0 || p.TotalPages != 1 {
		t.Errorf("liste vide mal gérée")
	}
}

package main

import (
	"testing"

	"github.com/fixito-tech/API_Musique/musique"
)

// nouveauMorceau crée un morceau de test.
func nouveauMorceau(id int, titre, artiste, album, genre string, duree int, explicite bool) musique.Morceau {
	m := musique.Morceau{ID: id, Title: titre, Genre: genre, Duration: duree, Explicit: explicite}
	m.Artist.Name = artiste
	m.Album.Title = album
	return m
}

var morceauxTest = []musique.Morceau{
	nouveauMorceau(1, "Alors on danse", "Stromae", "Cheese", "Pop", 206, false),
	nouveauMorceau(2, "Halo", "Beyoncé", "I Am... Sasha Fierce", "R&B", 261, false),
	nouveauMorceau(3, "Lose Yourself", "Eminem", "8 Mile", "Rap/Hip Hop", 326, true),
}

func TestRechercher(t *testing.T) {
	cas := []struct {
		texte  string
		nombre int
	}{
		{"stromae", 1}, // par artiste, sans majuscule
		{"HALO", 1},    // par titre, en majuscules
		{"8 mile", 1},  // par album
		{"beyonce", 1}, // sans l'accent
		{"o", 3},       // plusieurs résultats
		{"inconnu", 0}, // aucun résultat
		{"   ", 0},     // recherche vide
	}
	for _, c := range cas {
		if got := len(rechercher(morceauxTest, c.texte)); got != c.nombre {
			t.Errorf("rechercher(%q) = %d résultats, attendu %d", c.texte, got, c.nombre)
		}
	}
}

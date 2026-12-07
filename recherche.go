package main

import (
	"strings"

	"github.com/fixito-tech/API_Musique/musique"
)

// Remplace les lettres accentuées pour que "beyonce" trouve "Beyoncé".
var sansAccents = strings.NewReplacer(
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"à", "a", "â", "a", "ä", "a",
	"î", "i", "ï", "i",
	"ô", "o", "ö", "o",
	"ù", "u", "û", "u", "ü", "u",
	"ç", "c", "ñ", "n",
)

// normaliser met le texte en minuscules, sans accents ni espaces autour.
func normaliser(texte string) string {
	return sansAccents.Replace(strings.ToLower(strings.TrimSpace(texte)))
}

// rechercher garde les morceaux dont le titre, l'artiste ou l'album
// contient le texte tapé par l'utilisateur.
func rechercher(morceaux []musique.Morceau, texte string) []musique.Morceau {
	q := normaliser(texte)
	if q == "" {
		return nil
	}

	var resultats []musique.Morceau
	for _, m := range morceaux {
		if strings.Contains(normaliser(m.Title), q) ||
			strings.Contains(normaliser(m.Artist.Name), q) ||
			strings.Contains(normaliser(m.Album.Title), q) {
			resultats = append(resultats, m)
		}
	}
	return resultats
}

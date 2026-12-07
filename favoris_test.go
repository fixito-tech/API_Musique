package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFavoris(t *testing.T) {
	fichier := filepath.Join(t.TempDir(), "favoris.json")

	// Fichier absent : liste vide
	f := chargerFavoris(fichier)
	if len(f.Liste()) != 0 {
		t.Fatal("la liste devrait être vide au départ")
	}

	// Ajout, sans doublon
	f.Ajouter(morceauxTest[0])
	f.Ajouter(morceauxTest[1])
	f.Ajouter(morceauxTest[0])
	if len(f.Liste()) != 2 || !f.Contient(1) || !f.Contient(2) {
		t.Fatalf("après ajout : %d favoris, attendu 2", len(f.Liste()))
	}

	// Persistance : on relit le fichier
	if relu := chargerFavoris(fichier); len(relu.Liste()) != 2 {
		t.Fatalf("après relecture : %d favoris, attendu 2", len(relu.Liste()))
	}

	// Suppression
	f.Retirer(1)
	f.Retirer(999) // id absent : pas d'erreur
	if len(f.Liste()) != 1 || f.Contient(1) {
		t.Fatal("le favori 1 aurait dû être retiré")
	}

	// Fichier abîmé : on repart d'une liste vide sans planter
	os.WriteFile(fichier, []byte("pas du json"), 0644)
	if len(chargerFavoris(fichier).Liste()) != 0 {
		t.Fatal("un fichier illisible devrait donner une liste vide")
	}
}

package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"sync"

	"github.com/fixito-tech/API_Musique/musique"
)

// Fichier où la liste des favoris est enregistrée (commune à tous les visiteurs).
const fichierFavoris = "favoris.json"

// Favoris : la liste des morceaux favoris, gardée en mémoire et dans le fichier.
type Favoris struct {
	mu      sync.Mutex
	fichier string
	liste   []musique.Morceau
}

// chargerFavoris lit le fichier au démarrage. S'il n'existe pas, la liste est vide.
func chargerFavoris(fichier string) *Favoris {
	f := &Favoris{fichier: fichier}

	contenu, err := os.ReadFile(fichier)
	if errors.Is(err, os.ErrNotExist) {
		return f
	}
	if err != nil {
		log.Println("lecture des favoris impossible :", err)
		return f
	}
	if err := json.Unmarshal(contenu, &f.liste); err != nil {
		log.Println("fichier de favoris illisible, on repart d'une liste vide :", err)
		f.liste = nil
	}
	return f
}

// Liste renvoie une copie de la liste des favoris.
func (f *Favoris) Liste() []musique.Morceau {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]musique.Morceau(nil), f.liste...)
}

// Contient dit si un morceau est déjà dans les favoris.
func (f *Favoris) Contient(id int) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.position(id) >= 0
}

// Ajouter ajoute un morceau (s'il n'y est pas déjà) et enregistre le fichier.
func (f *Favoris) Ajouter(m musique.Morceau) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.position(m.ID) >= 0 {
		return nil
	}
	f.liste = append(f.liste, m)
	return f.sauvegarder()
}

// Retirer enlève un morceau des favoris et enregistre le fichier.
func (f *Favoris) Retirer(id int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	i := f.position(id)
	if i < 0 {
		return nil
	}
	f.liste = append(f.liste[:i], f.liste[i+1:]...)
	return f.sauvegarder()
}

// position renvoie l'index du morceau dans la liste, ou -1.
func (f *Favoris) position(id int) int {
	for i, m := range f.liste {
		if m.ID == id {
			return i
		}
	}
	return -1
}

// sauvegarder écrit la liste dans le fichier JSON.
func (f *Favoris) sauvegarder() error {
	contenu, err := json.MarshalIndent(f.liste, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(f.fichier, contenu, 0644)
}

package main

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/http"

	"github.com/fixito-tech/API_Musique/musique"
)

// Page contient tout ce dont les templates ont besoin.
type Page struct {
	Titre      string
	Actif      string // lien du menu à mettre en avant
	Morceaux   []musique.Morceau
	Morceau    *musique.Morceau
	Genres     []string
	Q          string // texte recherché
	Filtres    Filtres
	Pagination Pagination
	Erreur     string
	Code       int
	URL        string // adresse de la page actuelle
}

var templates = map[string]*template.Template{}

// Fonctions utilisables dans les templates
var fonctions = template.FuncMap{
	"duree": func(secondes int) string {
		return fmt.Sprintf("%d:%02d", secondes/60, secondes%60)
	},
	// carte prépare les infos d'une carte : le morceau, s'il est en favori,
	// et l'adresse où revenir après avoir cliqué sur le bouton favori.
	"carte": func(m musique.Morceau, retour string) Carte {
		return Carte{M: m, Favori: favoris.Contient(m.ID), Retour: retour}
	},
	"favori": func(id int) bool {
		return favoris.Contient(id)
	},
}

// Carte : ce qu'il faut pour afficher un morceau dans une grille.
type Carte struct {
	M      musique.Morceau
	Favori bool
	Retour string
}

// chargerTemplates prépare chaque page : base.html (header + footer) + la page.
func chargerTemplates() {
	pages := []string{"accueil", "collection", "recherche", "morceau", "favoris", "a-propos", "erreur"}
	for _, nom := range pages {
		templates[nom] = template.Must(
			template.New("base.html").Funcs(fonctions).ParseFiles("templates/base.html", "templates/"+nom+".html"),
		)
	}
}

// afficher génère la page dans un buffer avant de l'envoyer :
// si le template plante, on peut encore renvoyer une erreur 500 propre.
func afficher(w http.ResponseWriter, r *http.Request, nom string, code int, p Page) {
	p.URL = r.URL.RequestURI() // adresse de la page, pour les boutons favoris
	var buf bytes.Buffer
	if err := templates[nom].Execute(&buf, p); err != nil {
		log.Println("erreur template", nom, ":", err)
		http.Error(w, "Erreur interne du serveur", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	buf.WriteTo(w)
}

// afficherErreur affiche la page d'erreur avec le bon code HTTP.
func afficherErreur(w http.ResponseWriter, r *http.Request, code int, message string) {
	afficher(w, r, "erreur", code, Page{Titre: "Erreur", Code: code, Erreur: message})
}

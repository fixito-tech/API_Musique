package main

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/fixito-tech/API_Musique/musique"
)

const messageDeezerHS = "Le service Deezer ne répond pas pour le moment. Réessaie dans quelques minutes."

// GET / : page d'accueil
func accueilHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		afficherErreur(w, http.StatusNotFound, "Cette page n'existe pas.")
		return
	}

	p := Page{Titre: "Accueil", Actif: "accueil"}
	morceaux, genres, err := collection.Donnees()
	if err != nil {
		log.Println(err)
		p.Erreur = messageDeezerHS
	} else {
		p.Genres = genres
		if len(morceaux) > 8 {
			morceaux = morceaux[:8]
		}
		p.Morceaux = morceaux
	}
	afficher(w, "accueil", http.StatusOK, p)
}

// GET /collection : tous les morceaux
func collectionHandler(w http.ResponseWriter, r *http.Request) {
	morceaux, genres, err := collection.Donnees()
	if err != nil {
		log.Println(err)
		afficherErreur(w, http.StatusServiceUnavailable, messageDeezerHS)
		return
	}

	filtres := lireFiltres(r.URL.Query())
	resultats := filtrer(morceaux, filtres)
	pageMorceaux, pagination := paginer(resultats, "/collection", r.URL.Query())

	afficher(w, "collection", http.StatusOK, Page{
		Titre:      "Collection",
		Actif:      "collection",
		Morceaux:   pageMorceaux,
		Genres:     genres,
		Filtres:    filtres,
		Pagination: pagination,
	})
}

// GET /recherche?q=daft : résultats d'une recherche
func rechercheHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")

	morceaux, _, err := collection.Donnees()
	if err != nil {
		log.Println(err)
		afficherErreur(w, http.StatusServiceUnavailable, messageDeezerHS)
		return
	}

	resultats := rechercher(morceaux, q)
	pageMorceaux, pagination := paginer(resultats, "/recherche", r.URL.Query())

	afficher(w, "recherche", http.StatusOK, Page{
		Titre:      "Recherche",
		Actif:      "recherche",
		Q:          q,
		Morceaux:   pageMorceaux,
		Pagination: pagination,
	})
}

// GET /morceau?id=123 : détail d'un morceau
func morceauHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		afficherErreur(w, http.StatusBadRequest, "L'identifiant du morceau n'est pas valide.")
		return
	}

	m, err := client.Morceau(id)
	if errors.Is(err, musique.ErrIntrouvable) {
		afficherErreur(w, http.StatusNotFound, "Ce morceau n'existe pas sur Deezer.")
		return
	}
	if err != nil {
		log.Println(err)
		afficherErreur(w, http.StatusServiceUnavailable, messageDeezerHS)
		return
	}

	// Deezer ne donne pas le genre d'un morceau : on le reprend de la collection
	if dansCollection, ok := collection.Trouver(id); ok {
		m.Genre = dansCollection.Genre
	}

	afficher(w, "morceau", http.StatusOK, Page{Titre: m.Title, Morceau: m})
}

// GET /a-propos : présentation du projet et FAQ
func aProposHandler(w http.ResponseWriter, r *http.Request) {
	afficher(w, "a-propos", http.StatusOK, Page{Titre: "À propos", Actif: "a-propos"})
}

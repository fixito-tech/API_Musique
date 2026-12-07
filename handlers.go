package main

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/fixito-tech/API_Musique/musique"
)

const messageDeezerHS = "Le service Deezer ne répond pas pour le moment. Réessaie dans quelques minutes."

// GET / : page d'accueil
func accueilHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		afficherErreur(w, r, http.StatusNotFound, "Cette page n'existe pas.")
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
	afficher(w, r, "accueil", http.StatusOK, p)
}

// GET /collection : tous les morceaux, avec filtres et pagination
func collectionHandler(w http.ResponseWriter, r *http.Request) {
	morceaux, genres, err := collection.Donnees()
	if err != nil {
		log.Println(err)
		afficherErreur(w, r, http.StatusServiceUnavailable, messageDeezerHS)
		return
	}

	filtres := lireFiltres(r.URL.Query())
	resultats := filtrer(morceaux, filtres)
	pageMorceaux, pagination := paginer(resultats, "/collection", r.URL.Query())

	afficher(w, r, "collection", http.StatusOK, Page{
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
		afficherErreur(w, r, http.StatusServiceUnavailable, messageDeezerHS)
		return
	}

	resultats := rechercher(morceaux, q)
	pageMorceaux, pagination := paginer(resultats, "/recherche", r.URL.Query())

	afficher(w, r, "recherche", http.StatusOK, Page{
		Titre:      "Recherche",
		Actif:      "recherche",
		Q:          q,
		Morceaux:   pageMorceaux,
		Pagination: pagination,
	})
}

// GET /morceau?id=123 : détail d'un morceau
func morceauHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := lireID(w, r, r.URL.Query().Get("id"))
	if !ok {
		return
	}

	m, ok := trouverMorceau(w, r, id)
	if !ok {
		return
	}

	afficher(w, r, "morceau", http.StatusOK, Page{Titre: m.Title, Morceau: m})
}

// GET /favoris : la liste des favoris
func favorisHandler(w http.ResponseWriter, r *http.Request) {
	afficher(w, r, "favoris", http.StatusOK, Page{
		Titre:    "Favoris",
		Actif:    "favoris",
		Morceaux: favoris.Liste(),
	})
}

// POST /favoris/ajouter : ajoute le morceau id aux favoris
func ajouterFavoriHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		afficherErreur(w, r, http.StatusMethodNotAllowed, "Cette action se fait avec le bouton « Ajouter aux favoris ».")
		return
	}
	id, ok := lireID(w, r, r.FormValue("id"))
	if !ok {
		return
	}

	// On prend le morceau dans la collection, sinon on le demande à Deezer
	m, dansCollection := collection.Trouver(id)
	if !dansCollection {
		depuisDeezer, ok := trouverMorceau(w, r, id)
		if !ok {
			return
		}
		m = *depuisDeezer
	}

	if err := favoris.Ajouter(m); err != nil {
		log.Println(err)
		afficherErreur(w, r, http.StatusInternalServerError, "Impossible d'enregistrer le favori.")
		return
	}
	http.Redirect(w, r, adresseRetour(r), http.StatusSeeOther)
}

// POST /favoris/retirer : retire le morceau id des favoris
func retirerFavoriHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		afficherErreur(w, r, http.StatusMethodNotAllowed, "Cette action se fait avec le bouton « Retirer des favoris ».")
		return
	}
	id, ok := lireID(w, r, r.FormValue("id"))
	if !ok {
		return
	}

	if err := favoris.Retirer(id); err != nil {
		log.Println(err)
		afficherErreur(w, r, http.StatusInternalServerError, "Impossible de mettre à jour les favoris.")
		return
	}
	http.Redirect(w, r, adresseRetour(r), http.StatusSeeOther)
}

// GET /a-propos : présentation du projet et FAQ
func aProposHandler(w http.ResponseWriter, r *http.Request) {
	afficher(w, r, "a-propos", http.StatusOK, Page{Titre: "À propos", Actif: "a-propos"})
}

// ---------- Petites fonctions utiles ----------

// lireID transforme le texte en id. S'il n'est pas valide, affiche une erreur 400.
func lireID(w http.ResponseWriter, r *http.Request, texte string) (int, bool) {
	id, err := strconv.Atoi(texte)
	if err != nil || id <= 0 {
		afficherErreur(w, r, http.StatusBadRequest, "L'identifiant du morceau n'est pas valide.")
		return 0, false
	}
	return id, true
}

// trouverMorceau demande un morceau à Deezer et affiche l'erreur adaptée si besoin.
func trouverMorceau(w http.ResponseWriter, r *http.Request, id int) (*musique.Morceau, bool) {
	m, err := client.Morceau(id)
	if errors.Is(err, musique.ErrIntrouvable) {
		afficherErreur(w, r, http.StatusNotFound, "Ce morceau n'existe pas sur Deezer.")
		return nil, false
	}
	if err != nil {
		log.Println(err)
		afficherErreur(w, r, http.StatusServiceUnavailable, messageDeezerHS)
		return nil, false
	}

	// Deezer ne donne pas le genre d'un morceau : on le reprend de la collection
	if dansCollection, ok := collection.Trouver(id); ok {
		m.Genre = dansCollection.Genre
	}
	return m, true
}

// adresseRetour renvoie la page d'où vient l'utilisateur.
// On n'accepte que les adresses du site (qui commencent par un seul "/")
// pour ne pas pouvoir rediriger vers un autre site (open redirect).
func adresseRetour(r *http.Request) string {
	retour := r.FormValue("retour")
	if strings.HasPrefix(retour, "/") && !strings.HasPrefix(retour, "//") && !strings.HasPrefix(retour, "/\\") {
		return retour
	}
	return "/favoris"
}

package main

import (
	"net/url"
	"strconv"

	"github.com/fixito-tech/API_Musique/musique"
)

// Nombres de morceaux par page que l'utilisateur peut choisir.
var choixParPage = []int{10, 20, 30}

// Pagination contient ce qu'il faut pour afficher les liens de pages.
type Pagination struct {
	Page         int // page actuelle (commence à 1)
	TotalPages   int
	ParPage      int
	Total        int // nombre total de morceaux
	ChoixParPage []int
	Liens        []LienPage
	Precedente   string // adresse de la page précédente ("" s'il n'y en a pas)
	Suivante     string // adresse de la page suivante ("" s'il n'y en a pas)
}

// LienPage : un numéro de page cliquable, ou "…" pour les pages cachées.
type LienPage struct {
	Numero   int
	URL      string
	Courante bool
	Ellipse  bool
}

// paginer découpe la liste et renvoie seulement les morceaux de la page demandée.
// chemin est l'adresse de la page (ex : "/collection") et params ses paramètres
// actuels, pour garder les filtres ou la recherche dans les liens.
func paginer(morceaux []musique.Morceau, chemin string, params url.Values) ([]musique.Morceau, Pagination) {
	// Nombre par page : seulement 10, 20 ou 30, sinon 10
	parPage := choixParPage[0]
	if n, err := strconv.Atoi(params.Get("par_page")); err == nil {
		for _, choix := range choixParPage {
			if n == choix {
				parPage = n
			}
		}
	}

	total := len(morceaux)
	totalPages := (total + parPage - 1) / parPage // arrondi au-dessus
	if totalPages == 0 {
		totalPages = 1
	}

	// Page demandée : on la ramène entre 1 et totalPages
	page, err := strconv.Atoi(params.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}

	// Les morceaux de cette page
	debut := (page - 1) * parPage
	fin := debut + parPage
	if fin > total {
		fin = total
	}

	p := Pagination{
		Page:         page,
		TotalPages:   totalPages,
		ParPage:      parPage,
		Total:        total,
		ChoixParPage: choixParPage,
	}

	// lien construit l'adresse d'une page en gardant les autres paramètres
	lien := func(numero int) string {
		copie := url.Values{}
		for cle, valeurs := range params {
			copie[cle] = valeurs
		}
		copie.Set("page", strconv.Itoa(numero))
		copie.Set("par_page", strconv.Itoa(parPage))
		return chemin + "?" + copie.Encode()
	}

	if page > 1 {
		p.Precedente = lien(page - 1)
	}
	if page < totalPages {
		p.Suivante = lien(page + 1)
	}

	// On affiche la 1re page, la dernière, et 2 pages autour de la page actuelle
	for n := 1; n <= totalPages; n++ {
		if n == 1 || n == totalPages || (n >= page-2 && n <= page+2) {
			p.Liens = append(p.Liens, LienPage{Numero: n, URL: lien(n), Courante: n == page})
		} else if len(p.Liens) > 0 && !p.Liens[len(p.Liens)-1].Ellipse {
			p.Liens = append(p.Liens, LienPage{Ellipse: true})
		}
	}

	return morceaux[debut:fin], p
}

package musique

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Adresse de base de l'API Deezer (pas besoin de clé).
const baseURL = "https://api.deezer.com"

// ErrIntrouvable est renvoyée quand Deezer répond « no data » (code 800).
var ErrIntrouvable = errors.New("ressource introuvable")

// Client : ce qui sert à appeler Deezer.
// Il contient juste un client HTTP qui abandonne au bout de 10 secondes
// si Deezer ne répond pas (pour que le site ne reste pas bloqué).
type Client struct {
	http *http.Client
}

// New crée le client. On l'appelle une seule fois, dans main.go.
func New() *Client {
	return &Client{http: &http.Client{Timeout: 10 * time.Second}}
}

// Genre : un genre musical renvoyé par /genre.
type Genre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Morceau : un titre renvoyé par /chart/{id}/tracks ou /track/{id}.
type Morceau struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Link        string  `json:"link"`
	Duration    int     `json:"duration"` // en secondes
	Rank        int     `json:"rank"`     // popularité sur Deezer
	Explicit    bool    `json:"explicit_lyrics"`
	Preview     string  `json:"preview"`      // extrait MP3 de 30 s
	ReleaseDate string  `json:"release_date"` // seulement dans /track/{id}
	BPM         float64 `json:"bpm"`          // seulement dans /track/{id}
	Artist      struct {
		ID      int    `json:"id"`
		Name    string `json:"name"`
		Picture string `json:"picture_medium"`
	} `json:"artist"`
	Album struct {
		ID       int    `json:"id"`
		Title    string `json:"title"`
		Cover    string `json:"cover_medium"`
		CoverBig string `json:"cover_big"`
	} `json:"album"`
	Genre string `json:"genre"` // ajouté par nous, Deezer ne le donne pas
}

// getJSON appelle l'API et remplit v avec la réponse JSON.
// Elle gère les erreurs réseau, les codes HTTP et les erreurs Deezer.
func (c *Client) getJSON(chemin string, v any) error {
	resp, err := c.http.Get(baseURL + chemin)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("deezer : code HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// Deezer renvoie parfois un code 200 avec une erreur dans le JSON
	var reponseErreur struct {
		Error *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &reponseErreur) == nil && reponseErreur.Error != nil {
		if reponseErreur.Error.Code == 800 {
			return ErrIntrouvable
		}
		return fmt.Errorf("deezer : %s", reponseErreur.Error.Message)
	}

	return json.Unmarshal(body, v)
}

// Endpoint 1 : GET /genre, la liste des genres musicaux.
func (c *Client) Genres() ([]Genre, error) {
	var resultat struct {
		Data []Genre `json:"data"`
	}
	err := c.getJSON("/genre", &resultat)
	return resultat.Data, err
}

// Endpoint 2 : GET /chart/{id}/tracks, les morceaux les plus écoutés d'un genre.
func (c *Client) TopGenre(genreID, nombre int) ([]Morceau, error) {
	var resultat struct {
		Data []Morceau `json:"data"`
	}
	err := c.getJSON(fmt.Sprintf("/chart/%d/tracks?limit=%d", genreID, nombre), &resultat)
	return resultat.Data, err
}

// Endpoint 3 : GET /track/{id}, le détail d'un morceau.
func (c *Client) Morceau(id int) (*Morceau, error) {
	var m Morceau
	if err := c.getJSON(fmt.Sprintf("/track/%d", id), &m); err != nil {
		return nil, err
	}
	return &m, nil
}

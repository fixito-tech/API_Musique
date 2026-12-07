# DataDex Musique

Projet Ynov « DataDex : fetch & show ».

## Présentation

**Contexte :** réaliser un site web en Go qui récupère des données depuis une API REST et les affiche.

**Thème :** la musique. Le site rassemble les morceaux les plus écoutés sur Deezer, genre par genre
(Pop, Rap/Hip Hop, Rock, Electro…), soit environ 550 morceaux.

**Fonctionnalités :**

| Fonctionnalité | Détail |
|---|---|
| Recherche | Sur le titre, l'artiste et l'album, sans tenir compte des majuscules ni des accents |
| Filtres | Genre, durée (courte, moyenne, longue) et paroles explicites, cumulables |
| Pagination | 10, 20 ou 30 morceaux par page, au choix, sur la collection et la recherche |
| Favoris | Ajout et retrait, liste enregistrée dans `favoris.json` et commune à tous les visiteurs |
| Détail | Pochette, album, durée, date de sortie, popularité, extrait audio de 30 secondes |
| Erreurs | Pages d'erreur 400, 404, 405 et 503 ; le site ne plante pas si Deezer est hors ligne |

La recherche, les filtres, la pagination et les favoris sont codés à la main en Go :
le site récupère la collection une fois, puis la parcourt lui-même. Les fonctions de recherche
de l'API ne sont pas utilisées, et le site ne contient aucun JavaScript.

## Prérequis

- [Go](https://go.dev/dl/) 1.21 ou plus récent
- Une connexion Internet (pour joindre l'API Deezer)

Aucune clé d'API n'est nécessaire.

## Installation et lancement

```bash
git clone https://github.com/fixito-tech/API_Musique.git
cd API_Musique
go run .
```

Sous Windows, on peut aussi double-cliquer sur `start.bat`.

Ouvrir ensuite **http://localhost:8080** dans le navigateur. Pour utiliser un autre port :
`PORT=3000 go run .` (Linux/macOS) ou `$env:PORT=3000; go run .` (PowerShell).

Lancer les tests :

```bash
go test ./...
```

## Routes

| Méthode | Route | Description |
|---|---|---|
| GET | `/` | Accueil : présentation, liste des genres, top des morceaux |
| GET | `/collection` | Collection avec filtres et pagination. Paramètres : `genre`, `duree` (`courte`, `moyenne`, `longue`), `explicite` (`oui`, `non`), `par_page` (10, 20, 30), `page` |
| GET | `/recherche` | Résultats de recherche. Paramètres : `q`, `par_page`, `page` |
| GET | `/morceau` | Détail d'un morceau. Paramètre : `id` |
| GET | `/favoris` | Liste des favoris |
| POST | `/favoris/ajouter` | Ajoute un morceau aux favoris. Champs : `id`, `retour` (page où revenir) |
| POST | `/favoris/retirer` | Retire un morceau des favoris. Champs : `id`, `retour` |
| GET | `/a-propos` | Présentation du projet et retour d'expérience (FAQ) |
| GET | `/static/...` | Fichiers CSS |

Toute autre adresse affiche une page 404.

## API utilisée

[API Deezer](https://developers.deezer.com/api) : API REST publique, réponses en JSON, sans clé d'accès.
Limite : 50 requêtes par 5 secondes, ce qui ne gêne pas grâce au cache.

| Endpoint | Utilisation |
|---|---|
| `GET https://api.deezer.com/genre` | Liste des genres musicaux, pour construire la collection et le filtre par genre |
| `GET https://api.deezer.com/chart/{id_genre}/tracks` | Top des morceaux d'un genre. Appelé pour chaque genre, les résultats forment la collection |
| `GET https://api.deezer.com/track/{id}` | Détail d'un morceau (date de sortie, tempo, pochette grand format…) |

La collection est gardée en mémoire 15 minutes. Si Deezer ne répond plus, le site continue
avec la dernière collection récupérée.

## Organisation du code

```
main.go            démarrage du serveur et liste des routes
handlers.go        une fonction par page
collection.go      récupération et cache de la collection
recherche.go       FT1 recherche
filtres.go         FT2 filtres
pagination.go      FT3 pagination
favoris.go         FT4 favoris (fichier favoris.json)
pages.go           affichage des templates et des erreurs
musique/deezer.go  appels à l'API Deezer
templates/         pages HTML (base.html contient le header et le footer)
static/style.css   mise en forme
*_test.go          tests
```

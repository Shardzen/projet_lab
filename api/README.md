# Hype Tracker API — documentation

API REST **en lecture seule** sur des stars fictives (musique, sport, stream, influence, cuisine, tech, humour), leurs événements et les lieux où ils se déroulent.

- **URL de base :** `http://localhost:8080/api/v1`
- **Format :** JSON (UTF-8)
- **Méthode acceptée :** `GET` uniquement (sinon `405`)

## Lancer l'API

```bash
docker compose up        # depuis la racine du dépôt
# ou, sans Docker :
cd api && go run .
```

## Authentification

Toutes les routes, sauf `GET /api/v1` et les avatars, exigent une clé dans l'en-tête `X-API-Key` :

```bash
curl -H "X-API-Key: flemme-maximale" http://localhost:8080/api/v1/stars
```

| Cas | Réponse |
|---|---|
| En-tête absent | `401 missing_api_key` |
| Clé fausse | `401 invalid_api_key` |
| Clé passée en `?api_key=` | Acceptée, avec un en-tête `X-Warning` : c'est une mauvaise pratique |

## Routes

| Route | Description |
|---|---|
| `GET /api/v1` | Index : liste des routes. Sans clé. |
| `GET /api/v1/categories` | Catégories et nombre de stars par catégorie |
| `GET /api/v1/stars` | Stars, **paginées**. Filtre : `category` |
| `GET /api/v1/stars/{id}` | Une star |
| `GET /api/v1/stars/{id}/events` | Tous les événements d'une star (non paginé) |
| `GET /api/v1/events` | Événements, **paginés**, triés par date. Filtres : `status`, `star_id`, `venue_id` |
| `GET /api/v1/events/{id}` | Un événement |
| `GET /api/v1/venues` | Tous les lieux (non paginé) |
| `GET /api/v1/venues/{id}` | Un lieu |
| `GET /api/v1/venues/{id}/events` | Les événements d'un lieu |
| `GET /api/v1/avatars/{slug}` | Image d'une star (JPEG 512 × 512). Sans clé : une balise `<img>` ne peut pas envoyer d'en-tête |

> ⚠️ Les identifiants **ne se suivent pas** : il y a des trous. Ne devinez jamais un id, utilisez ceux que l'API vous donne.

## Pagination

Paramètres : `page` (défaut 1) et `limit` (défaut 10, maximum 50).

```json
{
  "data": [ { "id": 1, "name": "MC Flemme" } ],
  "meta":  { "page": 1, "limit": 10, "total": 37, "total_pages": 4 },
  "links": { "self": "…", "next": "…?page=2&limit=10", "prev": null, "first": "…", "last": "…" }
}
```

Sur la dernière page, `links.next` vaut `null`.

## Ressources

### Star

```json
{
  "id": 19,
  "slug": "gtattente",
  "name": "GTAttente",
  "category": "stream",
  "genre": "gaming",
  "bio": "A attendu GTA VI de 2013 jusqu'au 19 novembre 2026…",
  "members": [],
  "debut_year": 2013,
  "aura": 6000,
  "followers": 5217500,
  "emoji": "⏳",
  "avatar_url": "http://localhost:8080/api/v1/avatars/gtattente",
  "links": { "self": "…/stars/19", "events": "…/stars/19/events" }
}
```

- `members` est vide pour un artiste solo et rempli pour un groupe.
- `followers` **change chaque jour** : n'enregistrez pas cette valeur en dur.
- `aura` peut être négative, ou très grande.

### Événement

```json
{
  "id": 142,
  "star_id": 19,
  "venue_id": 22,
  "type": "live",
  "title": "GTAttente — nuit de lancement de GTA VI (enfin)",
  "starts_at": "2026-11-19T05:00:00Z",
  "status": "past",
  "postponed_count": 2,
  "previous_dates": ["2025-10-15T04:00:00Z", "2026-05-26T04:00:00Z"],
  "price_eur": 0,
  "sold_out": false,
  "links": { "self": "…", "star": "…/stars/19", "venue": "…/venues/22" }
}
```

- `starts_at` est en **UTC** (format RFC 3339). À vous de l'afficher à l'heure de Paris.
- `status` vaut `upcoming`, `ongoing`, `past` ou `cancelled`. Il est **calculé à l'instant de la requête** : un événement à venir aujourd'hui sera passé demain.
- `cancel_reason` n'apparaît que pour un événement annulé.
- `price_eur` à `0` signifie gratuit.
- Le lieu n'est **pas** inclus : seul `venue_id` est fourni. C'est à vous de faire la relation.

### Lieu

```json
{
  "id": 1, "name": "Salle Polyvalente de la Flemme", "city": "Laval",
  "country": "France", "country_code": "FR", "lat": 48.0707, "lon": -0.7734, "capacity": 800
}
```

## Erreurs

Toutes les erreurs ont la même forme :

```json
{ "error": { "status": 404, "code": "not_found", "message": "Aucune star avec l'id 999…" } }
```

| Statut | Code | Quand |
|---|---|---|
| 400 | `bad_request` | Paramètre invalide (`limit=99`, id non numérique…) |
| 401 | `missing_api_key` / `invalid_api_key` | Problème de clé |
| 404 | `not_found` | Ressource ou route inconnue |
| 405 | `method_not_allowed` | Autre méthode que GET |
| 429 | `rate_limited` | Trop de requêtes. Respectez l'en-tête `Retry-After` |
| 500 | `internal_error` | Panne (simulée) |

## Simuler une vraie API (pour les TD)

Sur **n'importe quelle** route :

| Paramètre | Effet |
|---|---|
| `?delay=3s` | La réponse met 3 secondes à arriver (30 s maximum) |
| `?status=503` | Renvoie directement cette erreur (400 à 599) |

Pour toute l'API, à régler dans `docker-compose.yml` :

| Variable | Effet |
|---|---|
| `API_LATENCY=2s` | Toutes les réponses sont lentes |
| `API_FAIL_RATE=0.3` | 30 % des requêtes échouent en 500 |
| `API_RATE_LIMIT=5` | Plus de 5 requêtes par seconde → 429 |
| `API_SEED=ma-promo` | Change les événements générés |
| `API_ANCHOR=2026-11-01` | Fige la date autour de laquelle les événements sont générés (par défaut : le 1er du mois courant) |
| `API_KEY=…` | Change la clé attendue |

## Easter eggs

Il y en a plusieurs. On ne vous dit pas où. Indices : regardez les en-têtes de réponse, les coordonnées GPS, et demandez-vous si un 404 dans l'URL donne forcément un 404 dans la réponse.

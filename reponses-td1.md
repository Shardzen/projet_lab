# Réponses — TD1 HTTP à la main

## 1. Premier contact

```bash
curl -i http://localhost:8080/api/v1
```

- Ligne de statut : `HTTP/1.1 200 OK`
- `Content-Type: application/json; charset=utf-8`
- Le serveur renvoie du JSON encodé en UTF-8.
- En-têtes observés notamment : `Content-Type`, `X-Aura`, `X-Powered-By` et `Date`.
- L'en-tête qui n'a rien à faire dans une API sérieuse est `X-Powered-By: Flemme/2.0` : il révèle une implémentation/infrastructure inutilement. Sa valeur n'a pas été stable à chaque appel : elle dépend de la requête. `X-Aura` est également un en-tête ludique propre à cet exercice.

## 2. La clé d'API

Sans clé :

```bash
curl -i http://localhost:8080/api/v1/stars
```

- Statut : `401 Unauthorized`
- Code : `missing_api_key`

Avec une mauvaise clé :

```bash
curl -i -H "X-API-Key: mauvaise" http://localhost:8080/api/v1/stars
```

- Statut : `401 Unauthorized`
- Code : `invalid_api_key`

Avec la bonne clé :

```bash
curl -i -H "X-API-Key: flemme-maximale" http://localhost:8080/api/v1/stars
```

- Statut : `200 OK`

Clé dans l'URL :

```bash
curl -i "http://localhost:8080/api/v1/stars?api_key=flemme-maximale"
```

Cela fonctionne, mais la réponse contient `X-Warning: API key sent in the URL`. Une clé ne doit jamais être dans une URL, car l'URL est conservée dans l'historique du navigateur, les journaux de serveur/proxy et parfois les référents. Elle est donc beaucoup plus facile à exposer qu'un en-tête HTTP.

## 3. Lire une ressource

```bash
curl -s -H "X-API-Key: flemme-maximale" http://localhost:8080/api/v1/stars/19
```

Champs principaux de la star `19` :

| Champ | Type JSON |
|---|---|
| `id` | nombre |
| `slug` | chaîne |
| `name` | chaîne |
| `category` | chaîne |
| `genre` | chaîne |
| `bio` | chaîne |
| `members` | tableau |
| `debut_year` | nombre |
| `aura` | nombre |
| `followers` | nombre |
| `emoji` | chaîne |
| `avatar_url` | chaîne |
| `links` | objet |

Le premier événement est récupéré avec :

```bash
curl -s -H "X-API-Key: flemme-maximale" http://localhost:8080/api/v1/stars/19/events
```

Son `venue_id` vaut `20`. Pour obtenir son lieu :

```bash
curl -s -H "X-API-Key: flemme-maximale" http://localhost:8080/api/v1/venues/20
```

La ville du premier événement est donc **New York**.

`starts_at` est en UTC. Le premier événement commence à `2026-01-26T19:00:00Z`. En janvier, Paris est à UTC+1 : il faut donc ajouter une heure, soit **lundi 26 janvier 2026 à 20 h 00 heure de Paris**.

Les champs pouvant changer sont notamment `followers` et le `status` des événements. `followers` augmente chaque jour en fonction de l'aura et de la croissance de la star ; `status` est calculé à partir de la date courante. Une application ne doit donc pas enregistrer ces valeurs définitivement : elle doit les récupérer régulièrement ou les recalculer à partir de l'heure courante.

## 4. La pagination

```bash
curl -s -H "X-API-Key: flemme-maximale" "http://localhost:8080/api/v1/stars"
```

- Nombre de stars renvoyées sur la page par défaut : `10`
- Nombre total de stars publiques : `37`
- Total de pages : `4`

Page 2 :

```bash
curl -s -H "X-API-Key: flemme-maximale" "http://localhost:8080/api/v1/stars?page=2&limit=10"
```

Dernière page :

```bash
curl -s -H "X-API-Key: flemme-maximale" "http://localhost:8080/api/v1/stars?page=4&limit=10"
```

Sur la dernière page, `links.next` vaut `null`.

```bash
curl -i -H "X-API-Key: flemme-maximale" "http://localhost:8080/api/v1/stars?limit=99"
```

- Statut : `400 Bad Request`
- Code : `bad_request`
- Message : `limit maximum : 50`

```bash
curl -i -H "X-API-Key: flemme-maximale" "http://localhost:8080/api/v1/stars?page=0"
```

- Statut : `400 Bad Request`
- Code : `bad_request`
- Message : `page doit être un entier ≥ 1`

Les identifiants ne se suivent pas : il y a des trous. Par exemple, la page finale contient `id: 67` après l'id `36`, ce qui surprend dans une liste conventionnelle.

## 5. Les erreurs

| Situation | Commande | Statut | Code |
|---|---|---:|---|
| Une star inexistante | `curl -i -H "X-API-Key: flemme-maximale" http://localhost:8080/api/v1/stars/999` | `404 Not Found` | `not_found` |
| Un id qui n'est pas un nombre | `curl -i -H "X-API-Key: flemme-maximale" http://localhost:8080/api/v1/stars/abc` | `400 Bad Request` | `bad_request` |
| Une route inexistante | `curl -i -H "X-API-Key: flemme-maximale" http://localhost:8080/api/v1/inconnue` | `404 Not Found` | `not_found` |
| Une méthode POST | `curl -i -X POST -H "X-API-Key: flemme-maximale" http://localhost:8080/api/v1/stars` | `405 Method Not Allowed` | `method_not_allowed` |
| Une catégorie inconnue | `curl -i -H "X-API-Key: flemme-maximale" "http://localhost:8080/api/v1/stars?category=xyz"` | `400 Bad Request` | `bad_request` |
| Panne simulée | `curl -i -H "X-API-Key: flemme-maximale" "http://localhost:8080/api/v1/stars/19?status=503"` | `503 Service Unavailable` | `simulated_error` |

Les **4xx** signalent une erreur due à la requête du client. Les **5xx** signalent une erreur côté serveur.

Il est logique de réessayer en cas d'erreur `5xx` temporaire (comme un `503`) ou avec une stratégie de retry/backoff pour certaines situations réseau. Une erreur `4xx` ne doit pas être répétée telle quelle tant que la requête ou les paramètres n'ont pas été corrigés.

## 6. La lenteur

```bash
time curl -s -H "X-API-Key: flemme-maximale" "http://localhost:8080/api/v1/venues?delay=5s"
```

La réponse prend environ `5 secondes` (`5.007 s` lors du test).

```bash
curl --max-time 2 -w "\nHTTP %{http_code} TIME %{time_total}s\n" -H "X-API-Key: flemme-maximale" "http://localhost:8080/api/v1/venues?delay=5s"
```

Côté client, la connexion est abandonnée après environ `2 secondes` : curl termine avec l'erreur `28 (Operation timeout)`, sans réponse HTTP (`HTTP 000`). Le délai côté API continue probablement côté serveur, mais le client ne l'attend plus.

Si un site web attend l'API pendant 30 secondes sans limite, l'utilisateur reste bloqué sur une interface qui semble figée : chargement excessif, pas de retour immédiat, frustration et risque de clics répétés. Il faut limiter l'attente côté client, afficher un chargement/timeout et proposer une nouvelle tentative ou un état d'erreur.

## Bonus — Easter eggs

### Théière : statut 418

```bash
curl -i -H "X-API-Key: flemme-maximale" http://localhost:8080/api/v1/teapot
```

- Statut : `418 I'm a teapot`
- Code : `im_a_teapot`

Ce statut célèbre vient du protocole HTTP fictif RFC 2324. Il illustre qu'un statut peut être surprenant tout en restant une réponse HTTP valide.

### Null Island : coordonnées à zéro

```bash
curl -i -H "X-API-Key: flemme-maximale" http://localhost:8080/api/v1/venues/34
```

Le lieu possède les coordonnées `lat: 0` et `lon: 0`, la « latitude 0 / longitude 0 » appelée Null Island. Les coordonnées sont trop rondes pour être un lieu normal et servent d'easter egg.

### Star 404

```bash
curl -i -H "X-API-Key: flemme-maximale" http://localhost:8080/api/v1/stars/404
```

Cette route retourne `200 OK` malgré son identifiant `404`. Elle contient la star cachée « Introuvable » et l'en-tête `X-Easter-Egg: Vous avez trouvé la star 404, et c'est un 200.` Cet easter egg montre qu'il ne faut pas confondre un nombre dans l'URL avec le code de statut HTTP : le statut décrit la réussite ou l'échec de la requête.

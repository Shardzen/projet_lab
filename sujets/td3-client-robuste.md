# TD3 — Un client robuste

**Objectif :** un client qui ne bloque jamais, qui distingue les erreurs et qui réessaie quand c'est utile.
**Livrable :** `go test ./internal/hype` entièrement **vert** dans le starter.

## 1. Le timeout

1. Dans `td/td2/main.go`, appelez `/api/v1/venues?delay=10s` avec un `http.Client{}` sans timeout. Combien de temps attendez-vous ?
2. Recommencez avec `http.Client{Timeout: 2 * time.Second}`. Affichez l'erreur obtenue.
3. Dans le starter, vérifiez que `New` crée bien un client avec un timeout. Pourquoi ne faut-il **jamais** utiliser `http.Get` (le client par défaut) dans un serveur ?

## 2. Classer les erreurs

Il existe trois familles d'échecs. Pour chacune, écrivez un petit test manuel et notez l'erreur Go obtenue :

| Famille | Comment la provoquer | Réessayer ? |
|---|---|---|
| Réseau (API éteinte, mauvais port) | arrêtez l'API | parfois |
| Erreur client 4xx | `/stars/999`, mauvaise clé | **jamais** |
| Erreur serveur 5xx ou 429 | `?status=503`, `API_FAIL_RATE` | oui, avec une pause |

Puis, dans le starter :
1. Faites en sorte que `errors.Is(err, hype.ErrNotFound)` soit vrai pour un 404 (méthode `Is` de `APIError`).
2. Utilisez `errors.As` pour récupérer le message renvoyé par l'API.

## 3. Réessayer intelligemment

1. Complétez `Client.get` : en cas d'erreur **temporaire** (`APIError.Temporary()`), réessayez jusqu'à `c.MaxRetries` fois, avec une pause qui augmente (300 ms, puis 600 ms…).
2. Pour un `429`, l'API envoie l'en-tête `Retry-After`. Respectez-le (bonus).
3. Testez en conditions réelles : dans `docker-compose.yml`, décommentez `API_FAIL_RATE: "0.3"`, relancez l'API et regardez ses logs pendant que votre client fait 20 appels.

## 4. La pagination complète

Implémentez `getAllPages` : appelez `page=1&limit=50`, puis les pages suivantes tant que `links.next` n'est pas `null`. Implémentez ensuite `Events`, `StarEvents`, `Venues` et `Categories`.

✅ Critère de fin : `go test ./internal/hype` passe entièrement.

## Pour aller plus loin

- Lancez l'API avec `API_RATE_LIMIT: "3"` : combien de pages pouvez-vous récupérer sans erreur 429 ?
- Mesurez le temps total pour récupérer toutes les données avec `API_LATENCY: 1s`. Comment le réduire ? Indice : goroutines.

# Réponses — TD3 Un client robuste

## 1. Le timeout

Sans timeout, la requête attend jusqu'à ce que le serveur réponde ou que la connexion soit interrompue. Avec `http.Client{Timeout: 2 * time.Second}`, elle échoue après environ deux secondes. L'erreur contient généralement `context deadline exceeded` et `Client.Timeout exceeded while awaiting headers` (le détail varie selon le système et le moment où le délai expire).

Dans le starter, `hype.New` configure le `http.Client` avec le timeout fourni. `http.Get` utilise `http.DefaultClient`, qui n'a pas de timeout par défaut : dans un serveur, une API bloquée pourrait donc immobiliser une goroutine et garder la requête du navigateur ouverte indéfiniment.

## 2. Classer les erreurs

| Famille | Exemple d'erreur observée | Réessayer ? |
|---|---|---|
| Réseau (API arrêtée) | `dial tcp ...: connectex: No connection could be made...` sous Windows | Parfois, si la panne semble temporaire |
| 4xx | `API 404 (not_found) : ...` ou `API 401 (...) : ...` | Non, corriger la requête ou la clé |
| 5xx / 429 | `API 503 (simulated_error) : ...` ou `API 429 (rate_limited) : ...` | Oui, avec une pause |

`APIError.Is` permet d'écrire `errors.Is(err, hype.ErrNotFound)` pour un 404. `errors.As(err, &apiErr)` récupère le `*hype.APIError`, dont le champ `Message` contient le message de l'API.

## 3. Réessayer intelligemment

`Client.get` retente les réponses 429 et 5xx au maximum `MaxRetries` fois. Le délai exponentiel est de 300 ms, puis 600 ms. Un en-tête `Retry-After` numérique ou au format date HTTP est respecté en priorité. Les erreurs 4xx ne sont pas réessayées. L'attente peut être interrompue par l'annulation du contexte.

Pour l'essai avec `API_FAIL_RATE: "0.3"`, décommenter cette variable dans `docker-compose.yml`, redémarrer l'API et lancer une boucle de 20 appels au client. Chaque requête apparaît dans les logs de l'API; les réponses 500 ponctuelles peuvent être suivies d'une nouvelle tentative. Le résultat exact varie à chaque exécution, car les échecs sont aléatoires.

## 4. La pagination complète

Le client demande les pages successives avec `limit=50` et s'arrête lorsque `links.next` vaut `null`. `Stars` et `Events` utilisent cette pagination. `StarEvents`, `Venues` et `Categories` décodent directement leurs tableaux JSON, conformément au contrat de l'API.

Vérification : depuis le dossier `starter`, `go test ./internal/hype`.

## Pour aller plus loin

- Avec `API_RATE_LIMIT: "3"`, une séquence rapide dépassant trois requêtes par seconde peut recevoir un 429. Une page de résultat implique une requête; le nombre de pages accessibles avant la limite dépend aussi des autres appels récents. Le client observe `Retry-After`.
- Avec `API_LATENCY: 1s`, chaque requête séquentielle ajoute environ une seconde. Les pages sont récupérées l'une après l'autre parce que le client doit lire `links.next` avant de connaître la suite. Les ressources indépendantes (stars, événements, lieux, catégories) peuvent être chargées en parallèle côté catalogue, tout en respectant le rate limit.

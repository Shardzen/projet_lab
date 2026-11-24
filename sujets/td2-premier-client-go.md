# TD2 — Premier client Go

**Objectif :** reproduire en Go ce que vous avez fait avec `curl` : envoyer une requête, vérifier le statut, décoder le JSON dans des structures.
**Livrable :** `td/td2/main.go` dans votre fork, puis une première version de `Client.get` dans le starter.

## 1. Un programme jetable

Créez `td/td2/main.go` (en dehors du starter). Uniquement avec la bibliothèque standard :

1. Créez une requête `GET http://localhost:8080/api/v1/stars/19` avec `http.NewRequest`, et ajoutez l'en-tête `X-API-Key`.
2. Envoyez-la avec un `http.Client`. Affichez `resp.StatusCode`.
3. Lisez le corps avec `io.ReadAll` et affichez-le tel quel.
4. **N'oubliez pas** `defer resp.Body.Close()`. Expliquez en une phrase ce qui arrive si on l'oublie sur un serveur qui fait des milliers d'appels.

## 2. Du JSON vers une structure

1. Écrivez une structure `Star` avec les tags JSON nécessaires (`json:"debut_year"`…).
2. Décodez la réponse avec `json.NewDecoder(resp.Body).Decode(&star)` et affichez `Nom (genre) — abonnés`.
3. Que se passe-t-il si votre structure a un champ qui n'existe pas dans le JSON ? Et si le JSON a un champ que votre structure n'a pas ? Testez les deux.
4. Ajoutez un champ `Members []string`. Que contient-il pour une star solo, et pour un groupe (id 3) ?

## 3. Une liste paginée

1. Décodez `GET /api/v1/stars` dans une structure qui représente l'enveloppe `data` / `meta` / `links`.
2. Affichez une ligne par star de la première page, puis `page X / Y`.
3. Pourquoi `links.next` doit-il être un `*string` (pointeur) plutôt qu'un `string` en Go ?

## 4. Les dates

1. Ajoutez à une structure `Event` le champ `StartsAt time.Time` avec le tag `json:"starts_at"`. Décodez `/api/v1/stars/19/events`.
2. Affichez chaque date à l'heure de Paris avec `time.LoadLocation("Europe/Paris")` et `t.In(loc)`.

## 5. Intégration dans le starter

Ouvrez `starter/internal/hype/client.go` et implémentez `Client.get`, **sans** les essais répétés pour l'instant :

- requête avec `http.NewRequestWithContext` et les en-têtes `X-API-Key`, `Accept`, `User-Agent` ;
- si le statut est ≥ 400, renvoyer un `*APIError` rempli à partir du JSON d'erreur ;
- sinon, décoder dans `out`.

Vérifiez votre travail avec `go test ./internal/hype -run 'TestStar|TestNotFound|TestUnauthorized'`.

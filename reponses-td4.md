# Réponses — TD4 Du client au site

## 1. Comprendre l'architecture

```text
Navigateur ──HTTP──▶ [ web : handlers + templates ] ──▶ [ catalog : cache, filtres ] ──▶ [ hype : client ] ──HTTP──▶ API
```

1. Seul `internal/hype` parle HTTP à l'API. Cette règle centralise la clé, les timeouts, le décodage JSON et les retries, et évite de dupliquer la logique d'accès.
2. Non. Le navigateur appelle le serveur web Go. Celui-ci transmet la clé d'API à l'API dans `X-API-Key`; elle reste côté serveur, dans la configuration, sans être incluse dans le HTML ou les requêtes du navigateur.
3. `catalog.API` décrit les opérations de données dont le catalogue a besoin. L'interface découple le catalogue du client HTTP concret et permet de lui fournir une implémentation simulée dans des tests.

## 2. Charger les données

`Store.fetch` récupère les stars, événements, lieux et catégories, puis `build` résout les relations et compose l'instantané. Une erreur est renvoyée avec le nom de la ressource concernée. Si l'API est indisponible avant le premier chargement, l'utilisateur voit une page 503 explicative. Si un instantané précédent existe, le site le sert avec un bandeau signalant que les données sont périmées; un nouvel accès après le rétablissement de l'API peut renouveler le cache.

Le verrou de `Store.Get` protège le chargement du cache : pour 30 rechargements simultanés alors que le cache est vide/expiré, un seul ensemble de chargements est effectué et les autres requêtes réutilisent l'instantané. Cela représente une requête pour les stars (37 éléments, sous la limite de 50), une par page d'événements, une pour les lieux et une pour les catégories.

## 3. La page détail

La page `/stars/{id}` affiche avatar, bio, aura, abonnés, membres éventuels et événements. Les heures sont formatées en heure de Paris par la fonction `date`; la page affiche aussi le lieu, la ville, le prix, le statut et le nombre de reports. Les gestionnaires renvoient 400 si l'identifiant n'est pas numérique et 404 si aucune star ne correspond.

## 4. Sécurité des templates

Avec `html/template`, `{{"<script>alert(1)</script>"}}` est échappé dans le HTML, sous une forme visible comme texte plutôt qu'exécuté comme script. Le code source contient des caractères échappés (`&lt;`, `&gt;`). `html/template` adapte l'échappement au contexte HTML et réduit le risque d'injection XSS; `text/template` ne le fait pas et ne doit pas servir à générer du HTML avec des données dynamiques.

## 5. Premiers filtres

`Filter.match` compare la catégorie sans tenir compte de la casse et cherche le texte (sans casse ni accents) dans le nom ou les membres. Par exemple, un formulaire avec `q=celine&category=influence` ajoute ces paramètres à l'URL et filtre sur Délulu Céline.

Vérification : depuis `starter`, exécuter `go test ./...`, puis lancer l'API et le site pour contrôler la page d'accueil et les URL `/stars/999` et `/stars/abc`.

# Grille d'évaluation

La note du module combine deux épreuves :

| Épreuve | Poids |
|---|---|
| Wooclap noté sur les principes et bonnes pratiques d'API | 30 % |
| Mini-projet : code et soutenance | 70 % |

## Mini-projet (/20)

| Critère | Points | Insuffisant | Attendu | Excellent |
|---|---|---|---|---|
| **Client d'API** : timeout, en-têtes, décodage, clé hors du code | 4 | Appels avec `http.Get`, clé en dur | Client dédié avec timeout, clé lue dans l'environnement | Contexte propagé, tests complets, `User-Agent` |
| **Gestion des erreurs** : 404, 4xx, 5xx, réseau, timeout | 3 | Erreurs ignorées ou `panic` | Erreurs distinguées, réessais des 5xx seulement | Backoff, `Retry-After`, messages utiles dans les logs |
| **Données** : pagination, relations, cache, mode dégradé | 3 | Une seule page récupérée, appel à chaque requête | Toutes les pages, cache, relations résolues | Appels parallèles, données en cache servies quand l'API tombe |
| **Filtres et recherche** | 3 | Moins de trois filtres | Tous les filtres combinables, passés dans l'URL | Recherche sans accents, tri, compteurs |
| **Visualisations** : carte et graphiques SVG | 2 | Absentes | Carte des lieux et deux graphiques corrects | Visualisations soignées et utiles, infobulles |
| **Architecture** : séparation client / métier / web / templates | 2 | Tout dans `main.go` | Paquets respectés, aucun appel à l'API depuis les handlers | Interfaces, testabilité démontrée |
| **Qualité** : gofmt, vet, README, commits | 1 | Code non formaté, aucun README | Propre, README clair | Historique Git exemplaire |
| **Soutenance** : démonstration et explication du code | 2 | Ne sait pas expliquer son code | Démonstration fluide, explications justes | Résiste aux pannes simulées en direct, recul critique |
| **Total** | **20** | | | |

Bonus : jusqu'à **+2 points**, plafonnés à 20, pour les fonctionnalités bonus et les easter eggs documentés.

Note individuelle : la note du binôme peut être modulée de ±3 points par membre, selon la qualité des explications en revue de code et la répartition des commits.

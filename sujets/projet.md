# Mini-projet — Hype Tracker

**En binôme. Dans votre fork du dépôt.**
Vous construisez un site web **100 % Go** (serveur HTTP, routage, `html/template`) qui consomme l'API Hype Tracker et présente ses données avec des filtres, une carte et des graphiques. **Aucun JavaScript** n'est autorisé : tout est calculé côté serveur.

## Ce qui est évalué

La **consommation de l'API** en premier lieu, puis la **séparation des responsabilités** dans le code. Le design compte peu : une page sobre et lisible suffit.

## Fonctionnalités obligatoires

### 1. Client d'API (paquet `internal/hype`)
- [ ] Tous les appels passent par un `Client` qui a un **timeout**.
- [ ] La clé d'API est lue dans une **variable d'environnement**, jamais écrite en dur dans le code ni commitée.
- [ ] Les erreurs sont distinguées : 404 (`ErrNotFound`), autres 4xx, 5xx/429, erreurs réseau et timeout.
- [ ] Les erreurs temporaires sont réessayées, les 4xx jamais.
- [ ] La pagination est suivie jusqu'au bout.
- [ ] `go test ./internal/hype` passe.

### 2. Données et relations (paquet `internal/catalog`)
- [ ] Les données sont mises en **cache** : le site ne rappelle pas l'API à chaque page.
- [ ] Si l'API tombe, le site affiche les dernières données connues avec un bandeau d'avertissement. S'il n'y a aucune donnée, une page d'erreur claire s'affiche.
- [ ] Les relations sont résolues : événement → lieu, star → événements.

### 3. Pages (paquet `internal/web` + `templates/`)
- [ ] **Accueil** : la liste des stars en cartes (avatar, nom, genre, abonnés, nombre d'événements à venir).
- [ ] **Détail d'une star** : infos complètes et tableau des événements (date à l'heure de Paris, lieu, prix, statut, reports, raison d'annulation).
- [ ] **Recherche** sur le nom, les membres, le genre et les villes des événements, insensible à la casse et aux accents.
- [ ] **Filtres combinables**, transmis en paramètres d'URL (un lien filtré doit pouvoir se partager) :
  - catégorie ;
  - intervalle d'années de début ;
  - solo ou groupe ;
  - pays d'un lieu où la star se produit ;
  - uniquement les stars qui ont des événements à venir.
- [ ] **Carte** des lieux des événements à venir, sans JavaScript : tuiles OpenStreetMap et points SVG positionnés en Go (voir `viz.go`).
- [ ] **Statistiques** : au moins **deux graphiques SVG** générés côté serveur.
- [ ] Pages d'erreur propres : 400, 404, 500 et 503.

### 4. Qualité
- [ ] `gofmt` et `go vet` ne signalent rien.
- [ ] Un `README.md` explique comment lancer le projet et décrit l'architecture.
- [ ] Des commits réguliers et lisibles, faits par les **deux** membres du binôme.

## Bonus (au choix)

- Appels à l'API en **parallèle** (goroutines), avec le temps gagné mesuré.
- Respect de l'en-tête `Retry-After` sur un 429.
- Tri des stars (aura, abonnés, nom) et pagination côté site.
- Calendrier des événements par mois, généré en HTML.
- Page « Lieu » : tous les événements d'un lieu, avec une mini-carte.
- Tests du catalogue avec une fausse API (l'interface `catalog.API` est faite pour ça).
- Gestion de Null Island : détecter et signaler les lieux aux coordonnées suspectes.
- Easter eggs de l'API trouvés et documentés.

## Jalons

| Séance | Attendu |
|---|---|
| 1–2 | Client terminé et tests verts, données en cache, page d'accueil fonctionnelle |
| 3–4 | Page détail, recherche, filtres |
| 5–6 | Carte, statistiques, pages d'erreur |
| 7 | Bonus, README, tests, nettoyage |
| 8 | **Soutenance** |

## Soutenance (15 min par binôme)

1. **Démonstration (5 min).** Le jury coupe l'API ou la ralentit en direct : votre site doit tenir le coup.
2. **Revue de code (7 min).** Le jury choisit un fichier, vous l'expliquez. Chaque membre doit pouvoir expliquer **tout** le code.
3. **Questions (3 min).**

Voir la [grille d'évaluation](grille-evaluation.md).

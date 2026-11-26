# Teach session state

## Meta
- date_started: 2026-11-26
- date_updated: 2026-11-26
- level: Beginner
- language_stack: Go
- status: in progress

## Project
- name: TD2 — Premier client Go
- path: c:\Users\joper\Documents\ynov\dev_web_conso_api\hype-tracker-consommation-api
- description: Comprendre les requêtes HTTP et le décodage JSON en Go, puis implémenter le client du starter sans utiliser de solution toute faite.

## KANBAN
| Status | Task | Sub-steps |
|--------|------|-----------|
| ✅ Done | Placement | 2 |
| ✅ Done | Programme jetable | 4 |
| 🔄 In progress | Décodage d'une star | 4 |
| ⬇ Todo | Liste paginée | 3 |
| ⬇ Todo | Dates Paris | 2 |
| ⬇ Todo | Intégration Client.get | 5 |

## Current task sub-steps
- [x] 1. Déclarer une structure Star avec les tags utiles
- [x] 2. Décoder la réponse JSON et afficher nom, genre et abonnés
- [x] 3. Tester un champ de structure absent du JSON et des propriétés JSON ignorées
- [ ] 4. Décoder Members pour une star solo et un groupe ← current

## Progress
- current_task: Décodage d'une star
- current_substep: 4. Décoder Members pour une star solo et un groupe
- attempt_count: 0

## Review history
| Date | Task | Code | Security | Practices | Open items |
|------|------|------|----------|-----------|------------|
| 2026-11-26 | Programme jetable | Requête construite, envoyée, statut 200 et JSON affiché | Clé d'exercice utilisée sur localhost | Vérification des erreurs et defer Body.Close | Ajouter un timeout pour des appels réels |

## Recap
### Concepts learned
- `net/http` construit une requête avec méthode, URL et corps; `Header.Set` ajoute l'authentification.
- `http.Client.Do` envoie la requête; il faut tester son erreur, fermer `resp.Body` avec `defer`, puis lire son statut.
- `io.ReadAll` lit le corps en octets, qui sont convertis en chaîne pour afficher le JSON.
- Un corps de réponse non fermé peut garder des sockets et ressources occupés et empêcher la réutilisation efficace des connexions.
- Une structure `Star` avec tags JSON associe les propriétés du JSON aux champs Go exportés.
- `json.Decoder` remplit les champs correspondants et ignore par défaut les propriétés JSON sans champ correspondant dans la structure.
- Quand une propriété JSON correspondante manque, un champ chaîne garde sa valeur zéro `""`.

### Blocking points overcome
- Aucun pour l'instant

### Good practices applied
- Analyse du TD2 avant l'implémentation
- Vérification de l'erreur avant d'utiliser la réponse HTTP
- Fermeture différée du corps de réponse et vérification de l'erreur de lecture

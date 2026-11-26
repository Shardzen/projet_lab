# Teach session state

## Meta
- date_started: 2026-11-26
- date_updated: 2026-11-26
- level: Beginner
- language_stack: Go 1.22
- status: in progress

## Project
- name: TD3 - client robuste
- path: C:\Users\joper\Documents\ynov\dev_web_conso_api\hype-tracker-consommation-api
- description: Completer le client Go du starter pour gérer les timeouts, classer les erreurs, réessayer les erreurs temporaires et suivre la pagination.

## KANBAN
| Status | Task | Sub-steps |
|--------|------|-----------|
| ✅ Done | 1. Le timeout | 3 |
| 🔄 In progress | 2. Classer les erreurs | 4 |
| ⬜ Todo | 3. Réessayer intelligemment | 3 |
| ⬜ Todo | 4. Pagination complète | 3 |

## Current task sub-steps
- [ ] 1. Provoquer une erreur réseau et observer l'erreur Go  ← current
- [ ] 2. Provoquer une réponse 4xx et distinguer erreur HTTP et erreur réseau
- [ ] 3. Provoquer une réponse 5xx/429 et décider si elle est temporaire
- [ ] 4. Comprendre errors.Is pour ErrNotFound et errors.As pour lire APIError

## Progress
- current_task: 2. Classer les erreurs
- current_substep: 1. Provoquer une erreur réseau et observer l'erreur Go
- attempt_count: 0

## Review history
| Date | Task | Code | Security | Practices | Open items |
|------|------|------|----------|------------|------------|
| 2026-11-26 | Programme jetable (TD2) | Requête construite, envoyée, statut et JSON vérifiés | Clé d'exercice utilisée sur localhost | Erreurs vérifiées et corps HTTP fermé | Timeout à observer dans le TD3 |
| 2026-11-26 | 1. Le timeout | Aucun code projet modifié; `New` configure le timeout fourni | Rien à signaler | Mesure sans timeout (~10 s) et avec 2 s (`context deadline exceeded`) | Aucun |

## Recap
### Concepts learned
- `net/http` construit et envoie des requêtes; vérifier l'erreur avant d'utiliser la réponse.
- Un corps HTTP doit être fermé, et `io.ReadAll` permet de lire sa réponse.
- `encoding/json` décode les champs correspondant aux tags et laisse les valeurs zéro pour les champs absents.
- Sans timeout, le client HTTP peut attendre sans limite; avec une limite courte, `client.Do` renvoie `context deadline exceeded` avant les en-têtes si le serveur tarde.
- Un timeout limite la durée d'attente d'un appel; il n'impose pas une limite globale au nombre de requêtes.

### Blocking points overcome
- Le timeout semblait ne pas fonctionner : l'appel lent a fini par produire une erreur dès que le client était réglé à 2 secondes.

### Good practices applied
- Analyse du sujet avant implémentation.
- Comparaison mesurée entre appel sans timeout (~10 s) et timeout 2 s (erreur attendue).
- Vérification des erreurs HTTP et fermeture différée des corps de réponse.

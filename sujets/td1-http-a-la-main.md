# TD1 — HTTP à la main

**Objectif :** comprendre ce qui circule entre un client et une API avant d'écrire la moindre ligne de Go.
**Outils :** `curl` pour la partie 1, puis `curl` ou **Postman** pour la suite (collection fournie : [`api/hype-tracker.postman_collection.json`](../api/hype-tracker.postman_collection.json), à importer dans Postman). Documentation : [`api/README.md`](../api/README.md).
**Livrable :** un fichier `reponses-td1.md` à la racine de votre fork, avec vos commandes et vos réponses.

> Rappel `curl` : `-i` affiche les en-têtes de la réponse, `-H "Nom: valeur"` ajoute un en-tête à la requête, `-X POST` change la méthode, `-s` masque la barre de progression.

## 1. Premier contact (avec curl)

1. Lancez l'API (`docker compose up`), puis exécutez `curl -i http://localhost:8080/api/v1`.
2. Repérez dans la réponse : la ligne de statut, trois en-têtes, et le corps. Quel est le `Content-Type` ? Que vous apprend-il ?
3. 
Content-Type: application/json; charset=utf-8

1. Un en-tête n'a rien à faire dans une API sérieuse. Lequel ? Relancez la commande : sa valeur change-t-elle ?
2. X-aura

## 2. La clé d'API

> À partir d'ici, vous pouvez passer à Postman. Équivalences : `-i` = onglet Headers de la réponse, `-H` = onglet Headers de la requête, paramètres = onglet Params, `--max-time` = Settings → Request timeout.

1. Appelez `GET /api/v1/stars` **sans** clé. Notez le statut et le message.
{
    "error": {
        "code": "missing_api_key",
        "message": "Il manque l'en-tête X-API-Key. Pas de clé, pas de chocolat.",
        "status": 401
    }
}
2. Recommencez avec une **mauvaise** clé, puis avec la bonne (`flemme-maximale`) dans l'en-tête `X-API-Key`.
{
    "error": {
        "code": "invalid_api_key",
        "message": "Clé d'API invalide. Bien essayé.",
        "status": 401
    }
}
3. Essayez maintenant `?api_key=flemme-maximale` dans l'URL. Ça fonctionne, mais lisez les en-têtes de la réponse. Expliquez en deux phrases pourquoi une clé ne doit jamais se trouver dans une URL.
 
## 3. Lire une ressource

1. Récupérez la star `19`. Listez ses champs et le **type JSON** de chacun : chaîne, nombre, booléen, tableau, objet ou `null`.
2. Appelez `/api/v1/stars/19/events`. L'objet événement contient un `venue_id`, mais pas le lieu lui-même. Comment obtenir la ville du premier événement ? Faites-le.
3. "city": "New York",
4. Dans quel fuseau horaire est `starts_at` ? Convertissez à la main la date du premier événement en heure de Paris.
5. "2026-01-26T19:00:00Z",
6.  lundi 26 janvier 2026 à 20h00
7. Relancez `/api/v1/stars/19` à quelques minutes d'intervalle, ou demain. Quel champ peut changer, et pourquoi est-ce important pour une application ?
sont nb de followers ou sont aura
## 4. La pagination

1. Appelez `/api/v1/stars`. Combien de stars sont renvoyées ? Combien y en a-t-il au total ?
2. 37
3. la page a une limit a 10
4. Récupérez la page 2, puis la dernière page, en utilisant `links`. Que vaut `links.next` sur la dernière page ?
5. Essayez `?limit=99`, puis `?page=0`. Notez les statuts.
6. Les identifiants se suivent-ils ? Trouvez au moins une star dont l'id surprend.

## 5. Les erreurs

Pour chaque ligne, donnez la commande, le statut obtenu et le `code` d'erreur :

| Situation | Commande | Statut | Code |
|---|---|---|---|
| Une star qui n'existe pas | | | |
| Un id qui n'est pas un nombre | | | |
| Une route qui n'existe pas | | | |
| Une méthode `POST` | | | |
| Une catégorie inconnue | | | |
| Une panne serveur simulée (`?status=503`) | | | |

Puis répondez : quelle famille de statuts (4xx ou 5xx) signale une erreur du **client**, et laquelle une erreur du **serveur** ? Pour laquelle a-t-il du sens de réessayer ?

## 6. La lenteur

1. Lancez `time curl -s -H "X-API-Key: flemme-maximale" "http://localhost:8080/api/v1/venues?delay=5s"`. Combien de temps ?
2. Recommencez avec `--max-time 2`. Que se passe-t-il côté client ? Regardez aussi les logs de l'API.
3. Si votre site web attend l'API sans limite et que l'API met 30 secondes à répondre, que vit l'utilisateur ?

## Bonus — Chasse aux easter eggs 🥚

L'API en cache plusieurs. Chaque easter egg trouvé et **expliqué** (quelle requête, quel comportement, quelle notion HTTP il illustre) rapporte un point bonus. Pistes : un statut à trois chiffres très célèbre, des coordonnées un peu trop rondes, une star qui ne figure dans aucune liste.

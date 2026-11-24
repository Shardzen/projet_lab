# TD4 — Du client au site

**Objectif :** brancher le client sur un serveur web Go et générer des pages HTML avec `html/template`.
**Livrable :** la page d'accueil du starter affiche les 37 stars, et la page détail d'une star fonctionne.

## 1. Comprendre l'architecture

Lisez `main.go`, `internal/catalog/catalog.go` et `internal/web/web.go`, puis complétez ce schéma dans votre `README` :

```
Navigateur ──HTTP──▶ [ web : handlers + templates ] ──▶ [ catalog : cache, filtres ] ──▶ [ hype : client ] ──HTTP──▶ API
```

Répondez :
1. Quel est le seul paquet autorisé à parler HTTP à l'API ? Pourquoi est-ce une bonne règle ?
2. Le navigateur appelle-t-il l'API directement ? Où transite la clé d'API ? Pourquoi est-ce plus sûr ?
3. À quoi sert l'interface `catalog.API` ?

## 2. Charger les données

1. Implémentez `Store.fetch` : appelez `Stars`, `Events`, `Venues` et `Categories`, gérez les erreurs, puis appelez `build`.
2. Relancez l'application : la page d'accueil doit afficher toutes les stars.
3. Arrêtez l'API et rechargez la page. Que voit l'utilisateur ? Relancez l'API : le site repart-il ?
4. Le cache dure 5 minutes. Combien d'appels à l'API fait votre site si 30 étudiants rechargent la page d'accueil en même temps ? Vérifiez dans les logs de l'API.

## 3. La page détail

Complétez `templates/star.html` :
1. Avatar, nom, bio, aura, abonnés et, s'il y en a, la liste des membres.
2. Un tableau des événements : date à l'heure de Paris (fonction `date`), titre, lieu et ville, prix (fonction `price`), statut (fonction `status`). Ajoutez la mention « reporté ×N » quand c'est le cas.
3. Testez `/stars/999` et `/stars/abc` : vous devez obtenir de vraies pages 404 et 400, pas une page blanche.

## 4. Sécurité des templates

1. Dans un template, affichez `{{"<script>alert(1)</script>"}}`. Que voit-on dans le navigateur ? Regardez le code source de la page.
2. Expliquez pourquoi on utilise `html/template` et jamais `text/template` pour générer du HTML.

## 5. Premiers filtres

Implémentez `Filter.match` pour la catégorie et la recherche texte (nom, membres). Le formulaire de la page d'accueil envoie déjà les bons paramètres : vérifiez dans l'URL après avoir cliqué sur « Filtrer ».

# Passation — guide pour les repreneurs

Ce document suffit à un nouvel étudiant développeur pour reprendre le projet.

## Ce qu'est Gumbel

V2 du site du BDS de l'ENSIIE : un seul binaire Go, contenu en fichiers texte
(`contenu/`), déployé sur Perso3 (ARISE) comme process utilisateur derrière
Apache. Simple, autonome, maintenable sans être développeur pour le contenu.

## Arborescence

```
conf.txt               configuration de l'instance (port, chemins...)
contenu/*.txt          tout le contenu éditable (voir docs/FORMAT-CONTENU.md)
assets/                logo + CSS embarqués
cmd/gumbel/main.go     point d'entrée unique
internal/kernel/       noyau : config, stockage (contenu), sessions, comptes
internal/components/   briques UI : boutons, cartes, icônes, palette
internal/pages/        une page = un fichier ; pages.go = routeur
docs/                  déploiement, mise en service, format de contenu
```

Règles : une page = un fichier dans `internal/pages` ; un composant utilisé par
au moins deux pages va dans `internal/components` ; le kernel ne connaît ni
HTTP ni HTML.

## Les règles d'or

1. **Jamais de modification de contenu en ligne.** On édite `contenu/*.txt`,
   puis on recharge (`SIGHUP`). Jamais de recompilation pour du contenu.
2. **La palette est fixée dans le code** (`internal/components/bibliotheque.go`),
   pas dans `conf.txt`.
3. **Un seul binaire**, assets et gabarits embarqués via `embed`.
4. Le back (SQLite, comptes, sessions, admin) est la **phase 1B** : voir la
   spec du projet pour le schéma de base et les routes prévues.

## Tâches courantes

| Tâche | Comment |
|---|---|
| Changer un texte du site | éditer `contenu/*.txt`, puis `kill -HUP <pid>` |
| Changer une couleur | `internal/components/bibliotheque.go` + `assets/style.css`, push -> CI -> redeploy |
| Ajouter une page | nouveau fichier dans `internal/pages/`, route dans `pages.go` |
| Ajouter un sport | bloc `[sport]` dans `contenu/sports.txt` |
| Voir si le site va bien | `GET /sante` (healthcheck) |
| Lancer en local | `go run ./cmd/gumbel` |
| Tester | `go test ./...` |

## Phases prévues

- **1A (fait)** : front complet, données de test, formulaires avec messages.
- **1B** : SQLite (`internal/kernel/bdd/`), comptes, sessions par cookie signé,
  validation admin (`/admin/comptes`, `/admin/membres`).
- **2** : inscriptions aux événements, paiement HelloAsso, moteur de scores.

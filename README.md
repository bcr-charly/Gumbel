# Gumbel

Gumbel est la V2 du site web du BDS de l'ENSIIE. Un seul binaire Go autonome,
contenu éditable dans des fichiers texte (`contenu/`), déployé sur **Perso3**
(serveur mutualisé ARISE) comme process utilisateur derrière le reverse proxy
Apache — port 1443, HTTPS terminé par Apache, domaine cible `bds.iiens.net`.
Pas de Docker : le serveur ne fait pas tourner de conteneurs.

## Démarrage rapide

```bash
go run ./cmd/gumbel          # http://127.0.0.1:8080 en local (conf.txt)
```

## Principes

- Un seul binaire, tout embarqué (assets, gabarits) via `embed`.
- Le contenu se modifie dans `contenu/*.txt`, sans recompiler : éditer le
  fichier puis recharger le serveur (`kill -HUP <pid>` ou redémarrage).
- La palette graphique du BDS est fixée dans le code
  (`internal/components/bibliotheque.go`), jamais dans `conf.txt`.
- Phase 1A : front uniquement (toutes les pages, données de test, formulaires
  avec messages de confirmation). La base SQLite, les comptes et l'admin
  arrivent en phase 1B.

## Documentation

- [docs/FORMAT-CONTENU.md](docs/FORMAT-CONTENU.md) — syntaxe des fichiers `contenu/`
- [docs/MISE-EN-SERVICE.md](docs/MISE-EN-SERVICE.md) — installation locale
- [docs/DEPLOIEMENT.md](docs/DEPLOIEMENT.md) — déploiement sur Perso3 (ARISE)
- [docs/PASSATION.md](docs/PASSATION.md) — guide pour les repreneurs du projet

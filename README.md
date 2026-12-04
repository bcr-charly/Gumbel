# Gumbel

Gumbel est la V2 du site web du BDS de l'ENSIIE. Un seul binaire Go autonome,
contenu éditable dans des fichiers texte (`contenu/`), déployable en conteneur
Docker (amd64 et arm64).

## Démarrage rapide

```bash
go run ./cmd/gumbel          # http://localhost:8080
docker compose up --build    # avec volumes contenu/ et data/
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
- [docs/DEPLOIEMENT.md](docs/DEPLOIEMENT.md) — déploiement Docker sur les serveurs de l'école
- [docs/PASSATION.md](docs/PASSATION.md) — guide pour les repreneurs du projet

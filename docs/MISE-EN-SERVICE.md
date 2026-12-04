# Mise en service (développement local)

## Prérequis

- Go 1.27+ (`go version`)
- Docker + compose (optionnel, pour tester l'image)

## Lancer le site en local

```bash
git clone <repo> && cd gumbel
go run ./cmd/gumbel
```

Le site répond sur http://localhost:8080 (port modifiable dans `conf.txt`).

## Modifier le contenu sans recompiler

1. Éditer un fichier dans `contenu/` (voir [FORMAT-CONTENU.md](FORMAT-CONTENU.md)).
2. Recharger le serveur : `kill -HUP $(pgrep -f 'gumbel$')`
   (ou redémarrer le processus/conteneur).

## Lancer avec Docker

```bash
GUMBEL_SECRET=$(openssl rand -hex 32) docker compose up --build
```

## Tests

```bash
go vet ./...
go test ./...
```

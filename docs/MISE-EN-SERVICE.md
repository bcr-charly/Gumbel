# Mise en service (développement local)

## Prérequis

- Go 1.27+ (`go version`)

## Lancer le site en local

```bash
git clone <repo> && cd gumbel
go run ./cmd/gumbel
```

Le site répond sur http://127.0.0.1:8080 en local (`conf.txt` ; sur Perso3 :
`0.0.0.0:1443` derrière le reverse proxy Apache).

## Modifier le contenu sans recompiler

1. Éditer un fichier dans `contenu/` (voir [FORMAT-CONTENU.md](FORMAT-CONTENU.md)).
2. Recharger le serveur : `kill -HUP $(pgrep -f 'gumbel$')`
   (ou redémarrer le processus/conteneur).

## Tests

```bash
go vet ./...
go test ./...
```

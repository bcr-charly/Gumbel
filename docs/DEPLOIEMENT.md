# Déploiement

## Cible

- Serveurs de l'école (association ARISE) en conteneur Docker, image multi-arch
  `ghcr.io/bcr-charly/gumbel` (amd64 ; arm64 prévu pour une Raspberry Pi du BDS).
- Domaine cible probable : `bds.iiens.net`.

## Pipeline

GitHub push -> CI (tests + build + image) -> pull sur le serveur -> `docker compose up -d`.

## Sur le serveur

```bash
export GUMBEL_SECRET=$(openssl rand -hex 32)   # secret des cookies de session (phase 1B)
docker compose pull
docker compose up -d
```

- Deux volumes montés : `./contenu` (contenu éditable) et `./data` (`bds.db` en phase 1B).
- Healthcheck : `GET /sante` (binaire + contenu chargé).
- Secrets via environnement (`GUMBEL_SECRET`), jamais dans l'image.

## Mise à jour du contenu (sans redeploiement)

Éditer les fichiers `contenu/` sur le serveur (dépôt SSH), puis :

```bash
docker kill --signal=HUP <conteneur>
```

## Objectifs Raspberry Pi

Binaire statique (`CGO_ENABLED=0`), image finale < 100 Mo, consommation mémoire modeste.

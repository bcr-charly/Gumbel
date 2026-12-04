# Déploiement — Perso3 (ARISE)

Spec v0.6 : l'hébergement cible est **Perso3**, le serveur Linux mutualisé
d'ARISE. Le site y tourne comme **process utilisateur** derrière le reverse
proxy Apache (HTTPS terminé côté visiteur, domaine cible `bds.iiens.net`).
**Pas de Docker** : Perso3 ne fait pas tourner de conteneurs, le binaire est
déployé directement.

## Contraintes Perso3 (docs ARISE)

- Accès : `ssh ARISEID@perso.iiens.net`, clé publique dans
  `~/.ssh/authorized_keys` du compte de l'asso (à la passation).
- Application dynamique : le binaire écoute en **HTTP sur le port 1443**,
  sur une interface accessible au proxy (`hote=0.0.0.0` dans `conf.txt`) —
  `127.0.0.1` seul ne reçoit que la boucle locale. Demande d'activation du
  reverse proxy à ARISE (sous-domaine `bds.iiens.net` → port 1443).
- Stockage :
  - `$HOME` (NFS, 50 Go) : code, `contenu/`, `conf.txt`, **sauvegardes** ;
  - `$VAR_HOME` (disque local rapide, quota **130 Mo**) : `bds.db` (SQLite)
    et sockets — la base n'est jamais dans `~/html` ni dans le dépôt git ;
  - `~/html` : racine web par défaut d'Apache (on n'y met rien : tout est
    servi par le binaire) ;
  - `$WEBLOG_DIR` : journaux web du compte (`gumbel.log` via `startup.sh`).
- Redémarrage du serveur : les processus sont arrêtés ; `~/startup.sh`
  relance le binaire au boot (voir `deploy/startup.sh`).
- Préfixe statique Apache possible (ex. `/static/` → `~/static`) : inutile
  ici, les assets sont embarqués dans le binaire. (Question ouverte à ARISE.)

## Base de données

**SQLite retenu** (un fichier dans `$VAR_HOME`, portable vers la RPi, pas de
dépendance réseau). L'option MariaDB mutualisé d'ARISE (`mysql.iiens.net`,
port 3306, identifiants du compte de l'asso) est **écartée mais documentée** :
elle reste une piste si le besoin change.

En phase 1B, le binaire utilisera un driver SQLite **pur Go sans CGO**
(ex. `modernc.org/sqlite`) : binaire statique livrable en une pièce et
cross-compilable vers arm64.

## Chaîne de déploiement

```
GitHub push (main) -> Actions : go vet + go test + build statique amd64/arm64
  -> secret SSH_PRIVATE_KEY -> ssh perso.iiens.net :
       git pull, remplacement du binaire, restart via ~/startup.sh
```

Secrets GitHub requis (Settings > Secrets, environment `perso3`) :
`SSH_PRIVATE_KEY`, `SSH_HOST` (`perso.iiens.net`), `SSH_USER` (compte ARISE
de l'asso). Le job `deploy` de `.github/workflows/ci.yml` ne tourne que sur
`push` vers `main`.

## Mise en service initiale sur Perso3 (une fois)

```bash
ssh ARISEID@perso.iiens.net
mkdir -p ~/gumbel && cd ~/gumbel
git clone <repo-url> .          # ou git init + remote + pull
cp conf.txt conf.txt            # garder le conf.txt du dépôt, port 1443
cp deploy/startup.sh ~/startup.sh && chmod u+x ~/startup.sh
# activer le reverse proxy bds.iiens.net -> 127.0.0.1:1443 auprès d'ARISE
~/startup.sh &                  # premier lancement
```

## Mises à jour

- **Code** : push sur `main` → CI déploie (voir ci-dessus).
- **Contenu** (`contenu/*.txt`, `scores.txt`) : éditer sur le serveur (SSH),
  puis recharger à chaud sans redémarrage : `pkill -HUP -f '/gumbel$'`,
  ou redémarrer le process. Jamais de recompilation pour du contenu.
- **Santé du site** : `GET https://bds.iiens.net/sante` (binaire + contenu
  chargés) ; journaux : `tail -f $WEBLOG_DIR/gumbel.log`.

## Note RPi (hors périmètre)

Si le BDS se dote un jour d'une Raspberry Pi, le même binaire statique
cross-compilé arm64 (job `build` de la CI) suffit — sans conteneur.

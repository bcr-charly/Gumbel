#!/bin/bash
# startup.sh — à copier dans ~/startup.sh sur Perso3 (ARISE).
# Perso3 exécute ~/startup.sh au boot pour relancer les applications
# (les processus utilisateurs sont arrêtés au redémarrage du serveur).
#
# Le binaire écoute en HTTP sur 0.0.0.0:1443 ; Apache fait le reverse
# proxy et termine le HTTPS côté visiteur (bds.iiens.net).
# Les logs vont dans $WEBLOG_DIR (journaux web du compte).

cd ~/gumbel || exit 1

export GUMBEL_CONF="$HOME/gumbel/conf.txt"
# Le secret des cookies de session (phase 1B) vient de l'environnement,
# jamais du dépôt git ni de ~/html.
export GUMBEL_SECRET="${GUMBEL_SECRET:-change-me}"

mkdir -p "$VAR_HOME"
LOG_DIR="${WEBLOG_DIR:-$HOME/logs}"
mkdir -p "$LOG_DIR"

exec ./gumbel >> "$LOG_DIR/gumbel.log" 2>&1

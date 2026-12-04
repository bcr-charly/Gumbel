# Format des fichiers de contenu

Tout le contenu du site se trouve dans `contenu/*.txt`. Aucun contenu n'est
modifiable en ligne : on édite le fichier, puis on recharge le serveur
(`SIGHUP` ou redémarrage du conteneur). Jamais de recompilation pour du contenu.

## Syntaxe

Un fichier est une suite de blocs :

```
# commentaire (ligne commençant par #)

[type]
cle: valeur
autre_cle: autre valeur
[/type]        ← optionnel : un nouveau [type] ferme le bloc précédent
```

- Une ligne `cle: valeur` doit toujours se trouver **à l'intérieur** d'un bloc.
- Les lignes vides et les commentaires sont ignorés.
- Un fichier ne doit contenir que des blocs (pas de texte libre).

## Fichiers et blocs attendus

| Fichier | Bloc | Clés |
|---|---|---|
| `sports.txt` | `[sport]` | `slug` (obligatoire, unique), `nom`, `responsable`, `fonction`, `contact`, `creneaux`, `adresse`, `horaires`, `photo` (image du sport dans `assets/sports/`), `description` |
| `evenements.txt` | `[evenement]` | `titre`, `date`, `lieu`, `description`, `inscription` (`ouverte` ou `fermee`), `logo` |
| `equipe.txt` | `[membre]` | `nom`, `prenom`, `role` (fonction), `contact`, `photo` (dans `assets/membres/`) |
| `competitions.txt` | `[competition]` | `nom`, `date`, `lieu`, `resultats` |
| `actus.txt` | `[actu]` | `titre`, `date`, `texte` |
| `clubs.txt` | `[club]` | `nom`, `description`, `contact` |
| `partenaires.txt` | `[partenaire]` | `nom`, `url`, `logo` |
| `statistiques.txt` | `[stat]` | `cle`, `valeur` |
| `scores.txt` | `[resultats]` puis `[score]` | `actif: oui/non` ; `sport`, `adversaire`, `score`, `date`, `lieu` |

## Règles d'affichage

- `scores.txt` : si `[resultats] actif: non` (ou aucun `[score]`), la case
  « Résultats du week-end » disparaît de l'accueil et la case « Inscriptions
  compétitions » s'élargit sur toute la largeur.
- `evenements.txt` : une case d'événement n'apparaît que si
  `inscription: ouverte`. Sinon, le texte affiché est
  « aucune inscription en cours ».

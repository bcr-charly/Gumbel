package assets

import "embed"

// FS embarque le logo, la feuille de style et les icônes : un seul binaire.
//
//go:embed logo.png style.css fond-accueil.jpg sports membres
var FS embed.FS

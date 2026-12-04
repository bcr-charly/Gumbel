package components

import (
	"html"
	"html/template"
)

// Palette du BDS, fixée définitivement dans le code (revue 2) :
// jamais éditable via conf.txt.
const (
	OrangeElectrique = "#F87908" // couleur principale
	OrangeSecondaire = "#F89B18" // couleur secondaire
	Accent           = "#FFB52E" // accent
	Relief           = "#F7C66A" // dégradé / relief
	Contour          = "#C94A0A" // contours
	Ombre            = "#8A1808" // ombres rouille foncé
	Ivoire           = "#FFF4DF" // fond ivoire
	Blanc            = "#FFFFFF" // fond blanc
)

// Eéchappe une chaîne pour l'insérer sans risque dans le HTML.
func Echapper(s string) string {
	return html.EscapeString(s)
}

// HTML marque une chaîne déjà sûre (produite par les composants eux-mêmes).
func HTML(s string) template.HTML {
	return template.HTML(s)
}

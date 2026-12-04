package components

import "fmt"

// Bouton rend un bouton/lien principal (orange électrique).
func Bouton(libelle, href string) string {
	return fmt.Sprintf(`<a class="bouton" href="%s">%s</a>`, Echapper(href), Echapper(libelle))
}

// BoutonSecondaire rend un bouton secondaire (fond blanc, contour rouille).
func BoutonSecondaire(libelle, href string) string {
	return fmt.Sprintf(`<a class="bouton secondaire" href="%s">%s</a>`, Echapper(href), Echapper(libelle))
}

// BoutonFormulaire rend un bouton de soumission de formulaire.
func BoutonFormulaire(libelle string) string {
	return fmt.Sprintf(`<button class="bouton" type="submit">%s</button>`, Echapper(libelle))
}

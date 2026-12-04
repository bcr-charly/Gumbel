package pages

import (
	"fmt"
	"net/http"
	"strings"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

// equipe rend la page de l'équipe BDS (/bds, design de reference section 5) :
// grille de cartes membres, chacune avec la photo [17] et la fonction.
func equipe(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder
		b.WriteString(`<h1>Le BDS</h1><p>Les membres du bureau des sports de l'ENSIIE.</p><div class="grille-equipe">`)
		for _, m := range n.Stockage().Membres() {
			photo := m.Photo
			if photo == "" {
				photo = "/assets/logo.png"
			}
			var carte strings.Builder
			fmt.Fprintf(&carte, `<article class="carte membre"><img class="photo-responsable" src="%s" alt="Photo de %s %s"><h3>%s %s</h3><div class="date">%s</div>`,
				components.Echapper(photo),
				components.Echapper(m.Prenom), components.Echapper(m.Nom),
				components.Echapper(m.Prenom), components.Echapper(m.Nom),
				components.Echapper(m.Role))
			if m.Contact != "" {
				fmt.Fprintf(&carte, `<p>Contact : %s</p>`, components.Echapper(m.Contact))
			}
			carte.WriteString(`</article>`)
			b.WriteString(carte.String())
		}
		b.WriteString(`</div>`)
		Rendre(w, Page{Titre: "BDS", Actif: "bds", Contenu: components.HTML(b.String())})
	}
}

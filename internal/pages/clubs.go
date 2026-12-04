package pages

import (
	"net/http"
	"strings"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

// clubs rend la page des clubs sportifs de l'école.
func clubs(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder
		b.WriteString(`<h1>Clubs</h1><div class="liste-cartes">`)
		for _, c := range n.Stockage().Clubs() {
			meta := ""
			if c.Contact != "" {
				meta = "Contact : " + c.Contact
			}
			b.WriteString(components.CarteSimple(c.Nom, meta, c.Description))
		}
		b.WriteString(`</div>`)
		Rendre(w, Page{Titre: "Clubs", Actif: "clubs", Contenu: components.HTML(b.String())})
	}
}

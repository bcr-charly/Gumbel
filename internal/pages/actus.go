package pages

import (
	"net/http"
	"strings"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

// actus rend les actualités du BDS.
func actus(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder
		b.WriteString(`<h1>Actus</h1><div class="liste-cartes">`)
		for _, a := range n.Stockage().Actus() {
			b.WriteString(components.CarteSimple(a.Titre, a.Date, a.Texte))
		}
		b.WriteString(`</div>`)
		Rendre(w, Page{Titre: "Actus", Actif: "actus", Contenu: components.HTML(b.String())})
	}
}

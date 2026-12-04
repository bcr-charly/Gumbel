package pages

import (
	"net/http"
	"strings"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

// competitions rend les résultats des compétitions (FFSU etc.).
func competitions(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder
		b.WriteString(`<h1>Compétitions</h1><p>Résultats des compétitions universitaires (FFSU).</p><div class="liste-cartes">`)
		for _, c := range n.Stockage().Competitions() {
			meta := c.Date
			if c.Lieu != "" {
				meta += " — " + c.Lieu
			}
			b.WriteString(components.CarteSimple(c.Nom, meta, c.Resultats))
		}
		b.WriteString(`</div>`)
		Rendre(w, Page{Titre: "Compétitions", Actif: "competitions", Contenu: components.HTML(b.String())})
	}
}

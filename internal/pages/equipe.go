package pages

import (
	"fmt"
	"net/http"
	"strings"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

// equipe rend la page des membres du BDS (/bds, en-tête "BDS").
func equipe(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder
		b.WriteString(`<h1>BDS</h1><p>Les membres du bureau des sports de l'ENSIIE.</p><div class="liste-cartes">`)
		for _, m := range n.Stockage().Membres() {
			meta := m.Role
			if m.Contact != "" {
				meta += " — " + m.Contact
			}
			b.WriteString(components.CarteSimple(
				fmt.Sprintf("%s %s", m.Prenom, m.Nom), meta, ""))
		}
		b.WriteString(`</div>`)
		Rendre(w, Page{Titre: "BDS", Actif: "bds", Contenu: components.HTML(b.String())})
	}
}

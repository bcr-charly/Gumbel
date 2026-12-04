package pages

import (
	"fmt"
	"net/http"
	"strings"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

// evenements rend les annonces / compétitions (/evenements).
// Case [16] : aucune inscription ouverte -> la case n'apparaît pas ;
// ouverte et non connecté -> clic vers /connexion (phase 1A, toujours le cas).
func evenements(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder
		b.WriteString(`<h1>Événements</h1>`)

		events := n.Stockage().Evenements()
		if len(events) == 0 {
			b.WriteString(`<p>Aucun événement annoncé pour le moment.</p>`)
		}

		// Cases [16] : uniquement les événements avec inscription ouverte.
		ouverts := n.Stockage().EvenementsOuverts()
		if len(ouverts) > 0 {
			b.WriteString(`<div class="case-conteneur"><h2>Inscriptions ouvertes</h2><div class="cases-evenements">`)
			for _, e := range ouverts {
				fmt.Fprintf(&b, `<a class="case-evenement" href="/connexion">%s<br><small>%s — %s</small></a>`,
					components.Echapper(e.Titre), components.Echapper(e.Date), components.Echapper(e.Lieu))
			}
			b.WriteString(`</div></div>`)
		}

		b.WriteString(`<h2>Tous les événements</h2><div class="liste-cartes">`)
		for _, e := range events {
			meta := e.Date
			if e.Lieu != "" {
				meta += " — " + e.Lieu
			}
			if !e.InscriptionOuverte {
				meta += " — aucune inscription en cours"
			}
			b.WriteString(components.CarteSimple(e.Titre, meta, e.Description))
		}
		b.WriteString(`</div>`)

		Rendre(w, Page{Titre: "Événements", Actif: "evenements", Contenu: components.HTML(b.String())})
	}
}

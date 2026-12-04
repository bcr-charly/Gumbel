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
		// La case affiche le logo de la compétition si fourni, sinon le titre.
		ouverts := n.Stockage().EvenementsOuverts()
		if len(ouverts) > 0 {
			b.WriteString(`<div class="case-conteneur"><h2>Inscriptions ouvertes</h2><div class="cases-evenements">`)
			for _, e := range ouverts {
				b.WriteString(caseEvenement(e))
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

// caseEvenement rend une case [16] cliquable vers /connexion (phase 1A :
// non connecté -> /connexion), avec le logo de la compétition si fourni.
func caseEvenement(e kernel.Evenement) string {
	var b strings.Builder
	b.WriteString(`<a class="case-evenement" href="/connexion">`)
	if e.Logo != "" {
		fmt.Fprintf(&b, `<img src="%s" alt="Logo %s" style="max-width:100%%;border-radius:8px"><br>`,
			components.Echapper(e.Logo), components.Echapper(e.Titre))
	}
	fmt.Fprintf(&b, `%s<br><small>%s — %s</small></a>`,
		components.Echapper(e.Titre), components.Echapper(e.Date), components.Echapper(e.Lieu))
	return b.String()
}

package pages

import (
	"fmt"
	"net/http"
	"strings"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

// accueil rend la page d'accueil (wireframe 5.1) :
// logo en grand, grille des sports [5], résultats du week-end [6],
// inscriptions aux compétitions [7], mentions légales [8] en pied de page.
func accueil(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stock := n.Stockage()

		var b strings.Builder
		b.WriteString(`<div class="hero"><img src="/assets/logo.png" alt="Logo BDS ENSIIE"></div>`)

		// Grille des sports [5]
		b.WriteString(`<section class="grille-sports" aria-label="Sports">`)
		for _, sp := range stock.Sports() {
			fmt.Fprintf(&b, `<a class="carte-sport" href="/sport/%s"><span class="icone">%s</span>%s</a>`,
				components.Echapper(sp.Slug), components.IconeSport(), components.Echapper(sp.Nom))
		}
		b.WriteString(`</section>`)

		// Cases [6] et [7]
		res := stock.Resultats()
		ouverts := stock.EvenementsOuverts()
		classe := "rangee-cases"
		if !res.Actif || len(res.Scores) == 0 {
			// Case [6] désactivée : elle disparaît et [7] occupe toute la largeur.
			classe = "rangee-cases pleine"
		}
		fmt.Fprintf(&b, `<div class="%s">`, classe)

		if res.Actif && len(res.Scores) > 0 {
			var contenu strings.Builder
			contenu.WriteString(`<ul>`)
			for _, sc := range res.Scores {
				fmt.Fprintf(&contenu, `<li><strong>%s</strong> — %s : <strong>%s</strong> (%s, %s)</li>`,
					components.Echapper(sc.Sport), components.Echapper(sc.Adversaire),
					components.Echapper(sc.Score), components.Echapper(sc.Date), components.Echapper(sc.Lieu))
			}
			contenu.WriteString(`</ul>`)
			b.WriteString(components.Carte("Résultats du week-end", components.HTML(contenu.String())))
		}

		var contenu7 strings.Builder
		if len(ouverts) == 0 {
			contenu7.WriteString(`<p>aucune inscription en cours</p>`)
		} else {
			contenu7.WriteString(`<p>Inscriptions ouvertes :</p><div class="boutons">`)
			for _, e := range ouverts {
				// Phase 1A : personne n'est connecté -> clic vers /connexion.
				fmt.Fprintf(&contenu7, `<a class="bouton" href="/connexion">%s — %s</a>`,
					components.Echapper(e.Titre), components.Echapper(e.Date))
			}
			contenu7.WriteString(`</div>`)
		}
		b.WriteString(components.Carte("Inscriptions compétitions", components.HTML(contenu7.String())))

		b.WriteString(`</div>`)

		Rendre(w, Page{Titre: "Accueil", Actif: "", Contenu: components.HTML(b.String())})
	}
}

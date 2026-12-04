package pages

import (
	"fmt"
	"net/http"
	"strings"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

// accueil rend la page d'accueil (design de reference, section 3) :
// hero ivoire avec grand logo + nom, grille 3x3 des sports [5],
// résultats du week-end [6], inscriptions compétitions [7].
func accueil(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stock := n.Stockage()

		var b strings.Builder
		// Zone hero : grand logo centré sur fond ivoire + nom du site.
		b.WriteString(`<div class="hero"><img src="/assets/logo.png" alt="Logo BDS ENSIIE"><div class="nom-site">BDS ENSIIE</div></div>`)

		// Grille des sports [5] : 9 cases carrées en 3 x 3.
		b.WriteString(`<section class="grille-sports" aria-label="Sports">`)
		for _, sp := range stock.Sports() {
			fmt.Fprintf(&b, `<a class="carte-sport" href="/sport/%s"><span class="icone">%s</span><span>%s</span></a>`,
				components.Echapper(sp.Slug), components.IconeSport(), components.Echapper(sp.Nom))
		}
		b.WriteString(`</section>`)

		// Cases [6] et [7] côte à côte.
		res := stock.Resultats()
		ouverts := stock.EvenementsOuverts()
		classe := "rangee-cases"
		if !res.Actif || len(res.Scores) == 0 {
			// Case [6] désactivée : elle disparaît, [7] occupe toute la largeur.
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
		contenu7.WriteString(`<p>Inscris-toi aux compétitions ouvertes :</p>`)
		if len(ouverts) == 0 {
			contenu7.WriteString(`<p><em>aucune inscription en cours</em></p>`)
		} else {
			contenu7.WriteString(`<div class="boutons">`)
			for _, e := range ouverts {
				// Phase 1A : non connecté -> /connexion.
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

package pages

import (
	"fmt"
	"net/http"
	"strings"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

// accueil rend la page d'accueil : plein écran, photo d'équipe en arrière-plan,
// logo BDS centré, puis grandes cases sports pleine largeur, puis cases [6] et [7].
func accueil(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stock := n.Stockage()

		var b strings.Builder
		// Hero plein écran : photo du BDS en fond, logo centré (pas de rectangle autour).
		b.WriteString(`<div class="hero"><img class="logo-grand" src="/assets/logo.png" alt="Logo BDS ENSIIE"><div class="nom-site">BDS ENSIIE</div></div>`)

		// Grille des sports [5] : mosaique 6 colonnes (style V1) —
		// 6 premières cases en 2x2, les 3 dernières en 2x1.
		b.WriteString(`<section class="grille-sports" aria-label="Sports">`)
		for i, sp := range stock.Sports() {
			photo := sp.Photo
			if photo == "" {
				photo = "/assets/logo.png"
			}
			classe := "carte-sport"
			if i >= 6 {
				classe += " derniere-rangee"
			}
			fmt.Fprintf(&b, `<a class="%s" href="/sport/%s" style="background-image:url('%s')"><span class="fond"></span><span class="nom">%s</span></a>`,
				classe, components.Echapper(sp.Slug), components.Echapper(photo), components.Echapper(sp.Nom))
		}
		b.WriteString(`</section>`)

		// Cases [6] et [7] : pleine largeur, empilées.
		res := stock.Resultats()
		ouverts := stock.EvenementsOuverts()
		classe := "rangee-cases"
		if !res.Actif || len(res.Scores) == 0 {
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

		Rendre(w, Page{Titre: "Accueil", Actif: "", Large: "plein-ecran", Contenu: components.HTML(b.String())})
	}
}

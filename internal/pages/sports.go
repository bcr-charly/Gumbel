package pages

import (
	"fmt"
	"net/http"
	"strings"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

// sports rend la grille des sports (/sports).
func sports(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder
		b.WriteString(`<h1>Sports</h1><section class="grille-sports">`)
		for _, sp := range n.Stockage().Sports() {
			fmt.Fprintf(&b, `<a class="carte-sport" href="/sport/%s"><span class="icone">%s</span>%s</a>`,
				components.Echapper(sp.Slug), components.IconeSport(), components.Echapper(sp.Nom))
		}
		b.WriteString(`</section>`)
		Rendre(w, Page{Titre: "Sports", Actif: "sports", Contenu: components.HTML(b.String())})
	}
}

// sport rend une page par sport (/sport/{slug}, wireframe 5.2).
func sport(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		sp, ok := n.Stockage().Sport(slug)
		if !ok {
			http.Error(w, "sport introuvable", http.StatusNotFound)
			return
		}

		var b strings.Builder
		fmt.Fprintf(&b, `<h1>%s</h1>`, components.Echapper(sp.Nom))
		if sp.Description != "" {
			fmt.Fprintf(&b, `<p>%s</p>`, components.Echapper(sp.Description))
		}

		// [9] photo du responsable + [10] infos du responsable
		b.WriteString(`<div class="grille-2">`)
		photo := sp.Photo
		if photo == "" {
			photo = "/assets/logo.png"
		}
		b.WriteString(components.Carte("Responsable", components.HTML(
			fmt.Sprintf(`<img class="photo-responsable" src="%s" alt="Photo du responsable">`, components.Echapper(photo)))))
		var infos strings.Builder
		fmt.Fprintf(&infos, `<p><strong>%s</strong></p>`, components.Echapper(sp.Responsable))
		if sp.Contact != "" {
			fmt.Fprintf(&infos, `<p>Contact : %s</p>`, components.Echapper(sp.Contact))
		}
		if sp.Creneaux != "" {
			fmt.Fprintf(&infos, `<p>Créneaux : %s</p>`, components.Echapper(sp.Creneaux))
		}
		b.WriteString(components.Carte("Infos du responsable", components.HTML(infos.String())))
		b.WriteString(`</div>`)

		// [11] carte + [12] adresse et horaires
		b.WriteString(`<div class="grille-2">`)
		b.WriteString(components.Carte("Carte", components.HTML(
			fmt.Sprintf(`<div class="carte-carte">%s %s</div>`, components.IconePin(), components.Echapper(sp.Adresse)))))
		var adr strings.Builder
		if sp.Adresse != "" {
			fmt.Fprintf(&adr, `<p>%s</p>`, components.Echapper(sp.Adresse))
		}
		if sp.Horaires != "" {
			fmt.Fprintf(&adr, `<p>Horaires : %s</p>`, components.Echapper(sp.Horaires))
		}
		b.WriteString(components.Carte("Adresse et horaires des entraînements", components.HTML(adr.String())))
		b.WriteString(`</div>`)

		// [13] S'INSCRIRE + [14] résultats
		b.WriteString(`<div class="grille-2">`)
		var inscr strings.Builder
		inscr.WriteString(`<p>Inscris-toi à la section pour participer aux entraînements et compétitions.</p>`)
		// Phase 1A : non connecté -> /connexion (décision revue 3).
		inscr.WriteString(components.Bouton("S'INSCRIRE", "/connexion"))
		b.WriteString(components.Carte("Inscription", components.HTML(inscr.String())))

		var res strings.Builder
		trouve := false
		for _, sc := range n.Stockage().Resultats().Scores {
			if sc.Sport == sp.Nom {
				trouve = true
				fmt.Fprintf(&res, `<p><strong>%s</strong> — %s : <strong>%s</strong> (%s)</p>`,
					components.Echapper(sc.Adversaire), components.Echapper(sc.Sport),
					components.Echapper(sc.Score), components.Echapper(sc.Date))
			}
		}
		if !trouve {
			res.WriteString(`<p>Aucun résultat récent.</p>`)
		}
		b.WriteString(components.Carte("Résultats", components.HTML(res.String())))
		b.WriteString(`</div>`)

		// [15] case décorative contenant les cases [16]
		ouverts := n.Stockage().EvenementsOuverts()
		if len(ouverts) > 0 {
			var cases strings.Builder
			for _, e := range ouverts {
				fmt.Fprintf(&cases, `<a class="case-evenement" href="/connexion">%s<br><small>%s</small></a>`,
					components.Echapper(e.Titre), components.Echapper(e.Date))
			}
			b.WriteString(fmt.Sprintf(`<div class="case-conteneur"><h2>Événements à venir</h2><div class="cases-evenements">%s</div></div>`, cases.String()))
		}

		Rendre(w, Page{Titre: sp.Nom, Actif: "sports", Contenu: components.HTML(b.String())})
	}
}

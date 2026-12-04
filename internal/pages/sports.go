package pages

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

// sports rend la grille des sports (/sports) : 9 cases carrées en 3 x 3.
func sports(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder
		b.WriteString(`<h1>Sports</h1><section class="grille-sports">`)
		for i, sp := range n.Stockage().Sports() {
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
		Rendre(w, Page{Titre: "Sports", Actif: "sports", Contenu: components.HTML(b.String())})
	}
}

// sport rend une page par sport (/sport/{slug}, design de reference section 4).
func sport(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		sp, ok := n.Stockage().Sport(slug)
		if !ok {
			pageErreur(w, http.StatusNotFound, "Sport introuvable", "Ce sport n'existe pas (encore).")
			return
		}

		var b strings.Builder
		// Titre du sport en grand.
		fmt.Fprintf(&b, `<div class="titre-sport">%s</div>`, components.Echapper(sp.Nom))
		if sp.Description != "" {
			fmt.Fprintf(&b, `<p>%s</p>`, components.Echapper(sp.Description))
		}

		// [9] photo carrée du responsable + [10] infos (nom, fonction, contact, créneaux).
		b.WriteString(`<div class="grille-2">`)
		photo := sp.Photo
		if photo == "" {
			photo = "/assets/logo.png"
		}
		b.WriteString(components.Carte("Responsable", components.HTML(
			fmt.Sprintf(`<img class="photo-responsable" src="%s" alt="Photo du responsable de %s">`,
				components.Echapper(photo), components.Echapper(sp.Nom)))))
		var infos strings.Builder
		fmt.Fprintf(&infos, `<p><strong>%s</strong></p>`, components.Echapper(sp.Responsable))
		if sp.Fonction != "" {
			fmt.Fprintf(&infos, `<p>Fonction : %s</p>`, components.Echapper(sp.Fonction))
		}
		if sp.Contact != "" {
			fmt.Fprintf(&infos, `<p>Contact : %s</p>`, components.Echapper(sp.Contact))
		}
		if sp.Creneaux != "" {
			fmt.Fprintf(&infos, `<p>Créneaux : %s</p>`, components.Echapper(sp.Creneaux))
		}
		b.WriteString(components.Carte("Informations du responsable", components.HTML(infos.String())))
		b.WriteString(`</div>`)

		// [11] carte Google Maps embarquée + [12] adresse et horaires.
		b.WriteString(`<div class="grille-2">`)
		q := url.QueryEscape(sp.Adresse)
		b.WriteString(components.Carte("Carte", components.HTML(
			fmt.Sprintf(`<div class="carte-carte"><iframe title="Carte — %s" src="https://www.google.com/maps?q=%s&output=embed" loading="lazy" referrerpolicy="no-referrer-when-downgrade"></iframe></div>`,
				components.Echapper(sp.Adresse), q))))
		var adr strings.Builder
		if sp.Adresse != "" {
			fmt.Fprintf(&adr, `<p>%s</p>`, components.Echapper(sp.Adresse))
		}
		if sp.Horaires != "" {
			fmt.Fprintf(&adr, `<p><strong>Horaires :</strong> %s</p>`, components.Echapper(sp.Horaires))
		}
		b.WriteString(components.Carte("Adresse et horaires des entraînements", components.HTML(adr.String())))
		b.WriteString(`</div>`)

		// [13] S'INSCRIRE + [14] RÉSULTATS : deux boutons côte à côte.
		b.WriteString(`<div class="rangee-boutons">`)
		// Phase 1A : non connecté -> /connexion (décision revue 3).
		b.WriteString(components.Bouton("S'INSCRIRE", "/connexion"))
		b.WriteString(components.BoutonSecondaire("RÉSULTATS", "/competitions"))
		b.WriteString(`</div>`)

		// [15] case décorative + petites cases [16] (compétitions ouvertes).
		ouverts := n.Stockage().EvenementsOuverts()
		if len(ouverts) > 0 {
			var cases strings.Builder
			for _, e := range ouverts {
				cases.WriteString(caseEvenement(e))
			}
			b.WriteString(fmt.Sprintf(`<div class="case-conteneur"><h2>Événements à venir</h2><div class="cases-evenements">%s</div></div>`, cases.String()))
		}

		Rendre(w, Page{Titre: sp.Nom, Actif: "sports", Contenu: components.HTML(b.String())})
	}
}

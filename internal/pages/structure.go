package pages

import (
	"embed"
	"html/template"
	"net/http"

	"gumbel/internal/components"
)

//go:embed tpl
var tplFS embed.FS

var gabarit = template.Must(template.New("gumbel").ParseFS(tplFS, "tpl/*.html"))

// Page transporte les données d'une page vers le gabarit.
// Large = "plein-ecran" pour une page en pleine largeur (accueil).
type Page struct {
	Titre   string
	Actif   string
	Large   string
	Contenu template.HTML
}

// Rendre écrit une page complète (en-tête, navigation, pied de page).
func Rendre(w http.ResponseWriter, p Page) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := gabarit.ExecuteTemplate(w, "layout.html", p); err != nil {
		http.Error(w, "erreur interne", http.StatusInternalServerError)
	}
}

// pageErreur rend une page d'erreur stylée (design de reference section 9 :
// header + carte centrée sur fond ivoire + footer).
func pageErreur(w http.ResponseWriter, code int, titre, detail string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	_ = gabarit.ExecuteTemplate(w, "layout.html", Page{
		Titre: titre,
		Contenu: components.HTML(
			`<div class="page-centree"><div class="carte-formulaire"><h1>` +
				components.Echapper(titre) + `</h1><p>` + components.Echapper(detail) +
				`</p><p><a class="bouton" href="/">Retour à l'accueil</a></p></div></div>`),
	})
}

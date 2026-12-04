package pages

import (
	"embed"
	"html/template"
	"net/http"
)

//go:embed tpl
var tplFS embed.FS

var gabarit = template.Must(template.New("gumbel").ParseFS(tplFS, "tpl/*.html"))

// Page transporte les données d'une page vers le gabarit.
type Page struct {
	Titre   string
	Actif   string
	Contenu template.HTML
}

// Rendre écrit une page complète (en-tête, navigation, pied de page).
func Rendre(w http.ResponseWriter, p Page) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := gabarit.ExecuteTemplate(w, "layout.html", p); err != nil {
		http.Error(w, "erreur interne", http.StatusInternalServerError)
	}
}

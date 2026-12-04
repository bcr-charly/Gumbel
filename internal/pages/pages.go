package pages

import (
	"io/fs"
	"net/http"

	"gumbel/assets"
	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

// NewRouter enregistre toutes les routes de la phase 1A.
func NewRouter(n *kernel.Noyau) *http.ServeMux {
	mux := http.NewServeMux()

	sub, err := fs.Sub(assets.FS, ".")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServerFS(sub)))

	mux.HandleFunc("GET /{$}", accueil(n))
	mux.HandleFunc("GET /sports", sports(n))
	mux.HandleFunc("GET /sport/{slug}", sport(n))
	mux.HandleFunc("GET /bds", equipe(n))
	mux.HandleFunc("GET /evenements", evenements(n))
	mux.HandleFunc("GET /competitions", competitions(n))
	mux.HandleFunc("GET /actus", actus(n))
	mux.HandleFunc("GET /clubs", clubs(n))
	mux.HandleFunc("GET /connexion", connexionGET(n))
	mux.HandleFunc("POST /connexion", connexionPOST(n))
	mux.HandleFunc("GET /inscription", inscriptionGET(n))
	mux.HandleFunc("POST /inscription", inscriptionPOST(n))
	mux.HandleFunc("GET /compte", compte(n))
	mux.HandleFunc("GET /admin", adminPlaceholder(n))
	mux.HandleFunc("GET /mentions-legales", mentionsLegales(n))
	mux.HandleFunc("GET /sante", sante(n))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		pageErreur(w, http.StatusNotFound, "Page introuvable", "Cette page n'existe pas.")
	})
	return mux
}

// sante est le healthcheck technique (binaire + contenu chargé).
func sante(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !n.Sante() {
			http.Error(w, "contenu non chargé", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("OK"))
	}
}

func mentionsLegales(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		Rendre(w, Page{
			Titre: "Mentions légales",
			Contenu: components.HTML(
				`<div class="page-centree"><div class="carte-formulaire"><h1>Mentions légales</h1><p>Page en cours de rédaction. Le contenu définitif sera publié par le BDS de l'ENSIIE.</p></div></div>`),
		})
	}
}

// adminPlaceholder : l'interface d'administration arrive en phase 1B (réservée au rôle admin).
func adminPlaceholder(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		Rendre(w, Page{
			Titre: "Administration",
			Contenu: components.HTML(
				`<div class="page-centree"><div class="carte-formulaire"><h1>Administration</h1><p>Réservée au rôle <strong>admin</strong>. Disponible en phase 1B (validation des comptes, gestion des rôles).</p></div></div>`),
		})
	}
}

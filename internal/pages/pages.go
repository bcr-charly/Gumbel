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

// mentionsLegales : informations reprises du site V1 (Site-Web-BDS-ENSIIE).
func mentionsLegales(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		Rendre(w, Page{
			Titre: "Mentions légales",
			Contenu: components.HTML(
				`<div class="page-centree"><div class="carte-formulaire"><h1>Mentions légales</h1>
<p><strong>Éditeur :</strong> BDS de l'ENSIIE (bureau des sports de l'École nationale supérieure d'informatique pour l'industrie et l'entreprise).</p>
<p><strong>Adresse :</strong> 1 square de la Résistance, 91025 Évry-Courcouronnes.</p>
<p><strong>Contact :</strong> <a href="mailto:info@ensiie.fr">info@ensiie.fr</a> — <a href="tel:+33169367350">+33 (0)1 69 36 73 50</a></p>
<p><strong>Hébergement :</strong> Perso3, serveur mutualisé de l'association ARISE (perso.iiens.net).</p>
<p>© 2026 BDS ENSIIE — Gumbel. Site en français uniquement.</p>
</div></div>`),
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

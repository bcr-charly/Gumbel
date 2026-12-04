package pages

import (
	"net/http"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

// compte rend l'espace membre "mon compte" (phase 1B : infos modifiables,
// compétitions inscrites, suppression du compte).
func compte(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		Rendre(w, Page{
			Titre: "Mon compte",
			Contenu: components.HTML(
				`<div class="page-centree"><div class="carte-formulaire"><h1>Mon compte</h1><p>L'espace membre sera disponible en phase 1B. Connecte-toi d'abord depuis la page <a href="/connexion">connexion</a>.</p></div></div>`),
		})
	}
}

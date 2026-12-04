package pages

import (
	"net/http"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

// connexionGET rend la page de connexion (design de reference section 7) :
// carte centrée, titre CONNEXION, email, mot de passe, bascule vers
// l'inscription. Pas de lien « mot de passe oublié » (réservé à l'admin).
func connexionGET(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		Rendre(w, Page{
			Titre:   "Connexion",
			Contenu: components.HTML(formConnexion("")),
		})
	}
}

// connexionPOST : phase 1A, aucun compte n'est créé ; message informatif.
func connexionPOST(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			pageErreur(w, http.StatusBadRequest, "Formulaire invalide", "Merci de réessayer.")
			return
		}
		Rendre(w, Page{
			Titre: "Connexion",
			Contenu: components.HTML(
				`<div class="message">La connexion par compte arrive en phase 1B : en attendant, crée un compte puis attends la validation d'un admin.</div>` +
					formConnexion("")),
		})
	}
}

func formConnexion(message string) string {
	out := `<div class="carte-formulaire"><h1>Connexion</h1>`
	if message != "" {
		out += `<div class="message">` + components.Echapper(message) + `</div>`
	}
	out += `
<form class="formulaire" method="post" action="/connexion">
  <label for="email">email</label>
  <input id="email" name="email" type="email" required autocomplete="email">
  <label for="mdp">mot de passe</label>
  <input id="mdp" name="mdp" type="password" required autocomplete="current-password">
  ` + components.BoutonFormulaire("SE CONNECTER") + `
</form>
<p style="text-align:center">Pas encore de compte ? <a href="/inscription">Créer un compte</a></p>
</div>`
	return out
}

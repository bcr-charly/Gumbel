package pages

import (
	"net/http"
	"strings"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

// connexionGET rend le formulaire de connexion (éléments [18], [19], [20]).
// Pas de "mot de passe oublié" : réinitialisation uniquement par un admin.
func connexionGET(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		Rendre(w, Page{
			Titre: "Connexion",
			Contenu: components.HTML(formConnexion("") + `<p>` +
				components.BoutonSecondaire("Créer un compte", "/inscription") + `</p>`),
		})
	}
}

// connexionPOST : phase 1A, aucun compte n'est créé ; on affiche un message informatif.
func connexionPOST(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "formulaire invalide", http.StatusBadRequest)
			return
		}
		Rendre(w, Page{
			Titre: "Connexion",
			Contenu: components.HTML(
				`<div class="message">La connexion par compte arrive en phase 1B : en attendant, crée un compte puis attends la validation d'un admin.</div>` +
					formConnexion("") + `<p>` + components.BoutonSecondaire("Créer un compte", "/inscription") + `</p>`),
		})
	}
}

func formConnexion(message string) string {
	var b strings.Builder
	if message != "" {
		b.WriteString(`<div class="message">` + components.Echapper(message) + `</div>`)
	}
	b.WriteString(`<h1>Connexion</h1>
<form class="formulaire" method="post" action="/connexion">
  <label for="email">Email</label>
  <input id="email" name="email" type="email" required autocomplete="email">
  <label for="mdp">Mot de passe</label>
  <input id="mdp" name="mdp" type="password" required autocomplete="current-password">
  ` + components.BoutonFormulaire("Se connecter") + `
</form>`)
	return b.String()
}

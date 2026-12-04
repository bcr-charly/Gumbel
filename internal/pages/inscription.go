package pages

import (
	"net/http"
	"strings"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

const messageConfirmationInscription = "votre demande d'inscription a été prise en compte, votre compte sera activé dans les plus brefs délais"

// inscriptionGET rend le formulaire de création de compte (éléments [22] à [30]).
func inscriptionGET(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		Rendre(w, Page{Titre: "Inscription", Contenu: components.HTML(formInscription(""))})
	}
}

// inscriptionPOST : phase 1A, le formulaire affiche le message de confirmation
// prévu mais ne crée rien en base.
func inscriptionPOST(n *kernel.Noyau) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "formulaire invalide", http.StatusBadRequest)
			return
		}
		Rendre(w, Page{
			Titre: "Inscription",
			Contenu: components.HTML(
				`<div class="message">` + components.Echapper(messageConfirmationInscription) + `</div>` +
					formInscription("")),
		})
	}
}

func formInscription(message string) string {
	var b strings.Builder
	b.WriteString(`<h1>Inscription</h1>`)
	if message != "" {
		b.WriteString(`<div class="message">` + components.Echapper(message) + `</div>`)
	}
	b.WriteString(`
<form class="formulaire" method="post" action="/inscription">
  <label for="nom">Nom</label>
  <input id="nom" name="nom" type="text" required autocomplete="family-name">
  <label for="prenom">Prénom</label>
  <input id="prenom" name="prenom" type="text" required autocomplete="given-name">
  <label for="email">Email</label>
  <input id="email" name="email" type="email" required autocomplete="email">
  <label for="genre">Genre</label>
  <select id="genre" name="genre" required>
    <option value="m">m</option>
    <option value="f">f</option>
  </select>
  <label for="telephone">Téléphone</label>
  <input id="telephone" name="telephone" type="tel" autocomplete="tel">
  <label for="cursus">Cursus</label>
  <select id="cursus" name="cursus" required>
    <option value="FISE">FISE</option>
    <option value="FISA">FISA</option>
  </select>
  <label for="mdp">Mot de passe</label>
  <input id="mdp" name="mdp" type="password" required autocomplete="new-password">
  <label for="mdp2">Confirmer le mot de passe</label>
  <input id="mdp2" name="mdp2" type="password" required autocomplete="new-password">
  ` + components.BoutonFormulaire("Valider l'inscription") + `
</form>
<p>Pas encore de compte ? <a href="/connexion">Connexion</a></p>`)
	return b.String()
}

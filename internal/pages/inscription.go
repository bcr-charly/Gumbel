package pages

import (
	"net/http"
	"strings"

	"gumbel/internal/components"
	"gumbel/internal/kernel"
)

const messageConfirmationInscription = "votre demande d'inscription a été prise en compte, votre compte sera activé dans les plus brefs délais"

// inscriptionGET rend le formulaire de création de compte
// (design de reference section 8 : carte centrée, titre INSCRIPTION très gros,
// champs dans l'ordre nom, prénom, genre m/f, téléphone, cursus, mdp x2).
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
			pageErreur(w, http.StatusBadRequest, "Formulaire invalide", "Merci de réessayer.")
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
	b.WriteString(`<div class="carte-formulaire"><h1 class="tres-grand">Inscription</h1>`)
	if message != "" {
		b.WriteString(`<div class="message">` + components.Echapper(message) + `</div>`)
	}
	b.WriteString(`
<form class="formulaire" method="post" action="/inscription">
  <label for="nom">nom</label>
  <input id="nom" name="nom" type="text" required autocomplete="family-name">
  <label for="prenom">prénom</label>
  <input id="prenom" name="prenom" type="text" required autocomplete="given-name">
  <label for="email">email</label>
  <input id="email" name="email" type="email" required autocomplete="email">
  <span style="font-weight:600;color:var(--contour)">genre</span>
  <div class="bascule">
    <input id="genre-m" name="genre" type="radio" value="m" required>
    <label for="genre-m">m</label>
    <input id="genre-f" name="genre" type="radio" value="f">
    <label for="genre-f">f</label>
  </div>
  <label for="telephone">numéro de téléphone</label>
  <input id="telephone" name="telephone" type="tel" autocomplete="tel">
  <span style="font-weight:600;color:var(--contour)">cursus</span>
  <div class="bascule">
    <input id="cursus-fise" name="cursus" type="radio" value="FISE" required>
    <label for="cursus-fise">FISE</label>
    <input id="cursus-fisa" name="cursus" type="radio" value="FISA">
    <label for="cursus-fisa">FISA</label>
  </div>
  <label for="mdp">mot de passe</label>
  <input id="mdp" name="mdp" type="password" required autocomplete="new-password">
  <label for="mdp2">confirmer le mot de passe</label>
  <input id="mdp2" name="mdp2" type="password" required autocomplete="new-password">
  ` + components.BoutonFormulaire("Valider l'inscription") + `
</form>
<p style="text-align:center">Déjà un compte ? <a href="/connexion">Connexion</a></p>
</div>`)
	return b.String()
}

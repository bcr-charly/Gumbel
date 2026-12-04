package components

import (
	"fmt"
	"html/template"
	"strings"
)

// Carte rend une case générique avec un titre et un contenu HTML déjà sûr.
func Carte(titre string, contenu template.HTML) string {
	return fmt.Sprintf(`<section class="case"><h2>%s</h2>%s</section>`, Echapper(titre), contenu)
}

// CarteSimple rend une carte de liste (actus, clubs, compétitions...).
func CarteSimple(titre, meta, texte string) string {
	var b strings.Builder
	b.WriteString(`<article class="carte">`)
	fmt.Fprintf(&b, `<h3>%s</h3>`, Echapper(titre))
	if meta != "" {
		fmt.Fprintf(&b, `<div class="date">%s</div>`, Echapper(meta))
	}
	if texte != "" {
		fmt.Fprintf(&b, `<p>%s</p>`, Echapper(texte))
	}
	b.WriteString(`</article>`)
	return b.String()
}

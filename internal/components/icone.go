package components

import "fmt"

// Icônes SVG embarquées en ligne (aucune requête externe).

func iconeSVG(contenu string) string {
	return fmt.Sprintf(`<svg viewBox="0 0 24 24" width="28" height="28" fill="none" stroke="%s" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">%s</svg>`, Contour, contenu)
}

func IconeSport() string {
	return iconeSVG(`<circle cx="12" cy="12" r="9"/><path d="M12 3v18M3 12h18"/>`)
}

func IconeCalendrier() string {
	return iconeSVG(`<rect x="3" y="5" width="18" height="16" rx="2"/><path d="M3 10h18M8 3v4M16 3v4"/>`)
}

func IconeTrophee() string {
	return iconeSVG(`<path d="M8 4h8v5a4 4 0 0 1-8 0V4z"/><path d="M8 5H4a4 4 0 0 0 4 4M16 5h4a4 4 0 0 1-4 4M12 13v4M8 21h8M10 17h4"/>`)
}

func IconeUtilisateur() string {
	return iconeSVG(`<circle cx="12" cy="8" r="4"/><path d="M4 21c0-4 4-6 8-6s8 2 8 6"/>`)
}

func IconePin() string {
	return iconeSVG(`<path d="M12 21s-7-5.5-7-11a7 7 0 0 1 14 0c0 5.5-7 11-7 11z"/><circle cx="12" cy="10" r="2.5"/>`)
}

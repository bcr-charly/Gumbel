package kernel

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Bloc est un bloc de contenu lu dans un fichier contenu/*.txt.
// La clé "_type" porte le nom du bloc (ex. [sport]).
type Bloc map[string]string

// Stockage garde en mémoire le contenu des fichiers texte de contenu/.
// Il peut être rechargé à chaud (SIGHUP) sans recompilation ni redémarrage.
type Stockage struct {
	chemin   string
	mu       sync.RWMutex
	fichiers map[string][]Bloc
	pret     bool
}

func NouveauStockage(chemin string) *Stockage {
	return &Stockage{chemin: chemin, fichiers: map[string][]Bloc{}}
}

// Pret indique si un premier chargement a réussi.
func (s *Stockage) Pret() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.pret
}

// Recharger relit tous les fichiers .txt du répertoire de contenu.
func (s *Stockage) Recharger() error {
	fichiers := map[string][]Bloc{}
	entries, err := os.ReadDir(s.chemin)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".txt") {
			continue
		}
		blocs, err := parserFichier(filepath.Join(s.chemin, e.Name()))
		if err != nil {
			return fmt.Errorf("%s: %w", e.Name(), err)
		}
		fichiers[strings.TrimSuffix(e.Name(), ".txt")] = blocs
	}
	s.mu.Lock()
	s.fichiers = fichiers
	s.pret = true
	s.mu.Unlock()
	return nil
}

// Blocs renvoie une copie des blocs du fichier nommé (sans l'extension .txt).
func (s *Stockage) Blocs(nom string) []Bloc {
	s.mu.RLock()
	defer s.mu.RUnlock()
	src := s.fichiers[nom]
	out := make([]Bloc, len(src))
	copy(out, src)
	return out
}

// parserFichier lit un fichier de contenu au format bloc :
//
//	# commentaire
//	[type]
//	cle: valeur
//	[/type]   (optionnel : un nouveau [type] ferme le précédent)
func parserFichier(chemin string) ([]Bloc, error) {
	f, err := os.Open(chemin)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var blocs []Bloc
	var courant Bloc
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	ligne := 0
	for sc.Scan() {
		ligne++
		txt := strings.TrimSpace(sc.Text())
		if txt == "" || strings.HasPrefix(txt, "#") {
			continue
		}
		if strings.HasPrefix(txt, "[") && strings.HasSuffix(txt, "]") && !strings.Contains(txt, ":") {
			if courant != nil {
				blocs = append(blocs, courant)
			}
			courant = Bloc{"_type": strings.TrimSpace(txt[1 : len(txt)-1])}
			continue
		}
		if strings.HasPrefix(txt, "[/") {
			if courant != nil {
				blocs = append(blocs, courant)
				courant = nil
			}
			continue
		}
		if courant == nil {
			return nil, fmt.Errorf("ligne %d hors de tout bloc: %q", ligne, txt)
		}
		cle, valeur, ok := strings.Cut(txt, ":")
		if !ok {
			return nil, fmt.Errorf("ligne %d invalide: %q", ligne, txt)
		}
		courant[strings.TrimSpace(cle)] = strings.TrimSpace(valeur)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if courant != nil {
		blocs = append(blocs, courant)
	}
	return blocs, nil
}

// ---- Modèles de contenu (phase 1A : lus dans contenu/*.txt) ----

type Sport struct {
	Slug        string
	Nom         string
	Responsable string
	Fonction    string
	Contact     string
	Creneaux    string
	Adresse     string
	Horaires    string
	Photo       string
	Description string
}

func (s *Stockage) Sports() []Sport {
	var out []Sport
	for _, b := range s.Blocs("sports") {
		if b["_type"] != "sport" {
			continue
		}
		out = append(out, Sport{
			Slug:        b["slug"],
			Nom:         b["nom"],
			Responsable: b["responsable"],
			Fonction:    b["fonction"],
			Contact:     b["contact"],
			Creneaux:    b["creneaux"],
			Adresse:     b["adresse"],
			Horaires:    b["horaires"],
			Photo:       b["photo"],
			Description: b["description"],
		})
	}
	return out
}

func (s *Stockage) Sport(slug string) (Sport, bool) {
	for _, sp := range s.Sports() {
		if sp.Slug == slug {
			return sp, true
		}
	}
	return Sport{}, false
}

type Evenement struct {
	Titre              string
	Date               string
	Lieu               string
	Description        string
	InscriptionOuverte bool
	Logo               string
}

func (s *Stockage) Evenements() []Evenement {
	var out []Evenement
	for _, b := range s.Blocs("evenements") {
		if b["_type"] != "evenement" {
			continue
		}
		out = append(out, Evenement{
			Titre:              b["titre"],
			Date:               b["date"],
			Lieu:               b["lieu"],
			Description:        b["description"],
			InscriptionOuverte: strings.EqualFold(b["inscription"], "ouverte"),
			Logo:               b["logo"],
		})
	}
	return out
}

// EvenementsOuverts renvoie les événements dont les inscriptions sont ouvertes.
func (s *Stockage) EvenementsOuverts() []Evenement {
	var out []Evenement
	for _, e := range s.Evenements() {
		if e.InscriptionOuverte {
			out = append(out, e)
		}
	}
	return out
}

type Membre struct {
	Nom     string
	Prenom  string
	Role    string
	Contact string
	Photo   string
}

func (s *Stockage) Membres() []Membre {
	var out []Membre
	for _, b := range s.Blocs("equipe") {
		if b["_type"] != "membre" {
			continue
		}
		out = append(out, Membre{
			Nom:     b["nom"],
			Prenom:  b["prenom"],
			Role:    b["role"],
			Contact: b["contact"],
			Photo:   b["photo"],
		})
	}
	return out
}

type Actu struct {
	Titre string
	Date  string
	Texte string
}

func (s *Stockage) Actus() []Actu {
	var out []Actu
	for _, b := range s.Blocs("actus") {
		if b["_type"] != "actu" {
			continue
		}
		out = append(out, Actu{Titre: b["titre"], Date: b["date"], Texte: b["texte"]})
	}
	return out
}

type Club struct {
	Nom         string
	Description string
	Contact     string
}

func (s *Stockage) Clubs() []Club {
	var out []Club
	for _, b := range s.Blocs("clubs") {
		if b["_type"] != "club" {
			continue
		}
		out = append(out, Club{Nom: b["nom"], Description: b["description"], Contact: b["contact"]})
	}
	return out
}

type Competition struct {
	Nom       string
	Date      string
	Lieu      string
	Resultats string
}

func (s *Stockage) Competitions() []Competition {
	var out []Competition
	for _, b := range s.Blocs("competitions") {
		if b["_type"] != "competition" {
			continue
		}
		out = append(out, Competition{
			Nom:       b["nom"],
			Date:      b["date"],
			Lieu:      b["lieu"],
			Resultats: b["resultats"],
		})
	}
	return out
}

type Partenaire struct {
	Nom  string
	URL  string
	Logo string
}

func (s *Stockage) Partenaires() []Partenaire {
	var out []Partenaire
	for _, b := range s.Blocs("partenaires") {
		if b["_type"] != "partenaire" {
			continue
		}
		out = append(out, Partenaire{Nom: b["nom"], URL: b["url"], Logo: b["logo"]})
	}
	return out
}

type Statistique struct {
	Cle    string
	Valeur string
}

func (s *Stockage) Statistiques() []Statistique {
	var out []Statistique
	for _, b := range s.Blocs("statistiques") {
		if b["_type"] != "stat" {
			continue
		}
		out = append(out, Statistique{Cle: b["cle"], Valeur: b["valeur"]})
	}
	return out
}

type Score struct {
	Sport      string
	Adversaire string
	Score      string
	Date       string
	Lieu       string
}

type Resultats struct {
	Actif  bool
	Scores []Score
}

// Resultats lit contenu/scores.txt : bloc [resultats] actif: oui/non,
// puis un bloc [score] par résultat (cases [6] et [14]).
func (s *Stockage) Resultats() Resultats {
	var r Resultats
	for _, b := range s.Blocs("scores") {
		switch b["_type"] {
		case "resultats":
			r.Actif = strings.EqualFold(b["actif"], "oui")
		case "score":
			r.Scores = append(r.Scores, Score{
				Sport:      b["sport"],
				Adversaire: b["adversaire"],
				Score:      b["score"],
				Date:       b["date"],
				Lieu:       b["lieu"],
			})
		}
	}
	return r
}
